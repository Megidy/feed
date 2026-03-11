package v1

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Megidy/feed/internal/controller/http/v1/request"
	"github.com/Megidy/feed/internal/controller/http/v1/response"
	"github.com/Megidy/feed/internal/entity"
	"github.com/Megidy/feed/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type MessageController struct {
	messageUseCase usecase.Message
}

func NewMessageController(message usecase.Message) *MessageController {
	return &MessageController{
		messageUseCase: message,
	}
}

func (c *MessageController) Create(ctx echo.Context) error {
	l := slog.Default()

	var req request.CreateMessageRequest
	err := ctx.Bind(&req)
	if err != nil {
		l.Warn("failed to parse request", "error", err)
		return response.NewErrorResponse(ctx, http.StatusBadRequest, err, "failed to parse request")
	}

	message, err := c.messageUseCase.Create(ctx.Request().Context(), req.Message)
	if err != nil {
		l.Warn("failed to create message", "error", err)
		return response.NewErrorResponse(ctx, http.StatusOK, err, "failed to create message")
	}

	return response.NewSuccessResponse(ctx, message, http.StatusAccepted)
}
func (c *MessageController) GetAllWithPagination(ctx echo.Context) error {
	l := slog.Default()

	limitStr := ctx.QueryParam("limit")
	offsetStr := ctx.QueryParam("offset")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	msgs, err := c.messageUseCase.GetAllWithPagination(ctx.Request().Context(), limit, offset)
	if err != nil {
		l.Error("failed to get all messages with pagination", "error", err)
		response.NewErrorResponse(ctx, http.StatusInternalServerError, err, "failed to get messages with pagination")
	}

	if msgs == nil {
		msgs = []entity.Message{}
	}

	return response.NewSuccessResponse(ctx, msgs, http.StatusOK)
}

func (c *MessageController) GetMessageEvent(ctx echo.Context) error {
	l := slog.Default()
	w := ctx.Response()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	msgCh := make(chan entity.Message, 10)
	id := uuid.NewString()

	l.Info("added event listener", "id", id)
	c.messageUseCase.SubscribeToMessageEvent(id, msgCh)
	defer c.messageUseCase.UnSubscribeFromMessageEvent(id)

	for {
		select {
		case <-ctx.Request().Context().Done():
			return nil
		case msg := <-msgCh:
			body, err := json.Marshal(msg)
			if err != nil {
				return err
			}
			event := response.Event{
				ID:   []byte(uuid.NewString()),
				Data: body,
			}
			if err := event.MarshalTo(w); err != nil {
				return err
			}
			if err := http.NewResponseController(w).Flush(); err != nil {
				return err
			}
		}
	}
}
