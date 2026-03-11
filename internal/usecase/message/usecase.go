package message

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Megidy/feed/internal/entity"
	"github.com/Megidy/feed/internal/repo"
	"github.com/google/uuid"
)

type UseCase struct {
	repo        repo.MessageRepo
	queue       repo.Queue
	consumerMap map[string]chan<- entity.Message
	stateLock   sync.Mutex
}

func New(queue repo.Queue, repo repo.MessageRepo) *UseCase {
	return &UseCase{
		repo:        repo,
		queue:       queue,
		consumerMap: make(map[string]chan<- entity.Message),
	}
}

func (uc *UseCase) Create(ctx context.Context, content string) (entity.Message, error) {
	msg := entity.Message{
		Id:        uuid.NewString(),
		Content:   content,
		CreatedAt: time.Now().UTC(),
	}

	err := uc.queue.PushMessage(ctx, msg)
	if err != nil {
		return entity.Message{}, fmt.Errorf("failed to push message: %w", err)
	}

	return msg, nil
}

func (uc *UseCase) GetAllWithPagination(ctx context.Context, limit, offset int) ([]entity.Message, error) {
	return uc.repo.GetAllWithPagination(ctx, limit, offset)
}

func (uc *UseCase) SubscribeToMessageEvent(id string, consumer chan<- entity.Message) {
	uc.stateLock.Lock()
	defer uc.stateLock.Unlock()

	uc.consumerMap[id] = consumer
}

func (uc *UseCase) UnSubscribeFromMessageEvent(id string) {
	uc.stateLock.Lock()
	defer uc.stateLock.Unlock()

	delete(uc.consumerMap, id)
}

func (uc *UseCase) AddMsgEventEmitter(emitter <-chan entity.Message) {
	go func() {
		for {
			msg, ok := <-emitter
			if !ok {
				return
			}
			uc.emitEventForClients(msg)

		}
	}()
}

func (uc *UseCase) emitEventForClients(msg entity.Message) {
	uc.stateLock.Lock()
	defer uc.stateLock.Unlock()
	for _, consumerCh := range uc.consumerMap {
		select {
		case consumerCh <- msg:
		default:
		}
	}
}
