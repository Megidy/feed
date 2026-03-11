package rmq

import (
	"time"

	"github.com/streadway/amqp"
)

func ConnectRMQ(url string) *amqp.Connection {
	for {
		conn, err := amqp.Dial(url)
		if err == nil {
			return conn
		}
		time.Sleep(2 * time.Second)
	}
}
