package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Megidy/feed/internal/config"
	"github.com/Megidy/feed/internal/entity"
	"github.com/Megidy/feed/internal/repo/queue"
	"github.com/google/uuid"
	"github.com/streadway/amqp"

	"github.com/Megidy/feed/pkg/rmq"
)

type app struct {
	ctx        context.Context
	stopWorker context.CancelFunc
	cfg        *config.Bot
	queue      *queue.Queue
	logger     *slog.Logger
	rmqConn    *amqp.Connection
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
	cfg, err := config.NewConfig[config.Bot]()
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}
	workerCtx, cancelWorker := context.WithCancel(context.Background())

	rabbitMq := rmq.ConnectRMQ(cfg.RMQUri)
	queue := queue.New(workerCtx, rabbitMq)
	return &app{
		ctx:        workerCtx,
		stopWorker: cancelWorker,
		cfg:        cfg,
		logger:     l,
		rmqConn:    rabbitMq,
		queue:      queue,
	}, nil
}

func (a *app) Start() <-chan error {
	errCh := make(chan error, 1)

	go func() {
		ticker := time.NewTicker(a.cfg.BotRate)

		for {
			<-ticker.C
			err := a.queue.PushMessage(a.ctx, entity.Message{
				Id:        uuid.NewString(),
				Content:   "Hello world!",
				CreatedAt: time.Now().UTC(),
			})
			if err != nil {
				a.logger.Error("failed to push message", "error", err)
				continue
			}
		}
	}()
	return errCh
}

func (a *app) Shutdown() error {
	a.logger.Info("shutting down application...")

	if a.rmqConn != nil {
		if err := a.rmqConn.Close(); err != nil {
			return fmt.Errorf("rmq close error: %w", err)
		}
	}

	return nil
}
