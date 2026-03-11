package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/Megidy/feed/internal/entity"
	"github.com/streadway/amqp"
)

const QueueName = "messages_queue"

type Queue struct {
	outerCtx   context.Context
	conn       *amqp.Connection
	msgEmitter chan entity.Message
}

func New(outerCtx context.Context, conn *amqp.Connection) *Queue {
	return &Queue{outerCtx: outerCtx, conn: conn, msgEmitter: make(chan entity.Message, 100)}
}

func (q *Queue) PushMessage(ctx context.Context, msg entity.Message) error {
	ch, err := q.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	q.declare(ch)

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal body: %w", err)
	}
	return ch.Publish("", QueueName, false, false, amqp.Publishing{
		ContentType: "text/plain",
		Body:        body,
	})
}

func (q *Queue) ConsumeMessages(handler func(ctx context.Context, msg entity.Message) error) error {
	l := slog.Default()
	ch, err := q.conn.Channel()
	if err != nil {
		return err
	}
	err = ch.Qos(10, 0, false)
	if err != nil {
		l.Warn("failed to set QoS", "error", err)
	}

	q.declare(ch)

	msgs, err := ch.Consume(QueueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for d := range msgs {
			var msg entity.Message
			err := json.Unmarshal(d.Body, &msg)
			if err != nil {
				l.Warn("failed to unmarshal body", "error", err)
				continue
			}

			err = q.handleMsg(handler, msg)
			if err != nil {
				l.Warn("failed to handle message", "error", err)
				continue
			}
			d.Ack(false)

			select {
			case q.msgEmitter <- msg:
			default:

			}
		}
	}()
	return nil
}

func (q *Queue) handleMsg(handler func(ctx context.Context, msg entity.Message) error, msg entity.Message) error {
	const ctxTimeout = time.Second * 10
	ctx, cancel := context.WithTimeout(q.outerCtx, ctxTimeout)
	defer cancel()

	select {
	case <-q.outerCtx.Done():
		return q.outerCtx.Err()
	default:
		return handler(ctx, msg)
	}
}

func (q *Queue) declare(ch *amqp.Channel) {
	ch.QueueDeclare(QueueName, true, false, false, false, nil)
}

func (q *Queue) GetMessageEmitter() <-chan entity.Message {
	return q.msgEmitter
}
