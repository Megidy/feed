package repo

import (
	"context"

	"github.com/Megidy/feed/internal/entity"
)

type (
	Queue interface {
		PushMessage(ctx context.Context, msg entity.Message) error
	}

	MessageRepo interface {
		Create(ctx context.Context, msg entity.Message) error
		GetAllWithPagination(ctx context.Context, limit, offset int) ([]entity.Message, error)
	}
)
