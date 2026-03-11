package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Megidy/feed/internal/config"
	router "github.com/Megidy/feed/internal/controller/http"
	v1 "github.com/Megidy/feed/internal/controller/http/v1"
	"github.com/streadway/amqp"

	"github.com/Megidy/feed/internal/repo/persistent"
	"github.com/Megidy/feed/internal/repo/queue"
	"github.com/Megidy/feed/internal/usecase/message"
	"github.com/Megidy/feed/pkg/rmq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

const gracefulCtxTimeout = time.Second * 10

type app struct {
	echo        *echo.Echo
	cfg         *config.Api
	pool        *pgxpool.Pool
	logger      *slog.Logger
	rmqConn     *amqp.Connection
	queue       *queue.Queue
	messageRepo *persistent.MessageRepo
	stopWorker  context.CancelFunc
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	a, err := NewApp(logger)
	if err != nil {
		logger.Error("failed to create new app", "error", err)
		os.Exit(1)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	errCh := a.Start()

	select {
	case err := <-errCh:
		logger.Error("critical error, shutting down", "error", err)
	case sig := <-sigChan:
		logger.Info("received signal, shutting down", "signal", sig.String())
	}

	if err := a.Shutdown(); err != nil {
		logger.Error("failed to shutdown gracefully", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}

func NewApp(l *slog.Logger) (*app, error) {
	cfg, err := config.NewConfig[config.Api]()
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	if len(cfg.HttpServerPort) > 0 && cfg.HttpServerPort[0] != ':' {
		cfg.HttpServerPort = ":" + cfg.HttpServerPort
	}

	workerCtx, cancelWorker := context.WithCancel(context.Background())

	iCtx, cancelDb := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelDb()

	pool, err := pgxpool.New(iCtx, cfg.DbUri)
	if err != nil {
		cancelWorker()
		return nil, fmt.Errorf("db connection error: %w", err)
	}

	rabbitMq := rmq.ConnectRMQ(cfg.RMQUri)
	qRepo := queue.New(workerCtx, rabbitMq)

	messageRepo := persistent.NewMessageRepo(pool)

	messageUseCase := message.New(qRepo, messageRepo)

	messageEmitter := qRepo.GetMessageEmitter()

	messageUseCase.AddMsgEventEmitter(messageEmitter)
	messageController := v1.NewMessageController(messageUseCase)

	e := echo.New()
	r := router.NewRouter(e, messageController)
	r.RegisterRoutes()

	return &app{
		echo:        e,
		cfg:         cfg,
		pool:        pool,
		logger:      l,
		rmqConn:     rabbitMq,
		queue:       qRepo,
		messageRepo: messageRepo,
		stopWorker:  cancelWorker,
	}, nil
}

func (a *app) Start() <-chan error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("starting message consumer worker")
		if err := a.queue.ConsumeMessages(a.messageRepo.Create); err != nil {
			if !errors.Is(err, amqp.ErrClosed) {
				a.logger.Error("consumer failed", "error", err)
				errCh <- err
			}
		}
	}()

	go func() {
		a.logger.Info("starting server", "port", a.cfg.HttpServerPort)
		if err := a.echo.Start(a.cfg.HttpServerPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	return errCh
}

func (a *app) Shutdown() error {
	a.logger.Info("shutting down application...")

	if a.stopWorker != nil {
		a.stopWorker()
	}

	ctx, cancel := context.WithTimeout(context.Background(), gracefulCtxTimeout)
	defer cancel()

	if err := a.echo.Shutdown(ctx); err != nil {
		return fmt.Errorf("http shutdown error: %w", err)
	}

	if a.pool != nil {
		a.pool.Close()
	}

	if a.rmqConn != nil {
		if err := a.rmqConn.Close(); err != nil {
			return fmt.Errorf("rmq close error: %w", err)
		}
	}

	return nil
}
