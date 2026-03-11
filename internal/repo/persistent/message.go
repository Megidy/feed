package persistent

import (
	"context"
	"fmt"

	"github.com/Megidy/feed/internal/entity"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepo struct {
	pool *pgxpool.Pool
}

func NewMessageRepo(pool *pgxpool.Pool) *MessageRepo {
	return &MessageRepo{
		pool: pool,
	}
}

func (r *MessageRepo) Create(ctx context.Context, msg entity.Message) error {
	query := `
INSERT INTO messages(id, content, created_at)
VALUES($1, $2, $3)
	`

	_, err := r.pool.Exec(ctx, query, msg.Id, msg.Content, msg.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return nil
}

func (r *MessageRepo) GetAllWithPagination(ctx context.Context, limit, offset int) ([]entity.Message, error) {
	query := `
SELECT id, content, created_at
FROM messages
ORDER BY created_at DESC
LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query rows: %w", err)
	}

	var resp = make([]entity.Message, 0, limit)

	for rows.Next() {
		var msg entity.Message
		err = rows.Scan(
			&msg.Id,
			&msg.Content,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		resp = append(resp, msg)
	}

	return resp, nil
}
