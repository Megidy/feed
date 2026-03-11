package usecase

import (
	"context"

	"github.com/Megidy/feed/internal/entity"
)

type (
	MessageWriter interface {
		Create(ctx context.Context, msg string) (entity.Message, error)
	}
	MessageReader interface {
		GetAllWithPagination(ctx context.Context, limit, offset int) ([]entity.Message, error)
		SubscribeToMessageEvent(id string, consumer chan<- entity.Message)
		UnSubscribeFromMessageEvent(id string)
	}
	Message interface {
		MessageWriter
		MessageReader
	}
)
