package queue

import (
	"fmt"

	"github.com/Ujjawal881/food-order-service/internal/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	Connection *amqp.Connection
	Channel    *amqp.Channel
)

func Connect(cfg *config.Config) error {
	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%s/",
		cfg.RabbitMQ.User,
		cfg.RabbitMQ.Password,
		cfg.RabbitMQ.Host,
		cfg.RabbitMQ.Port,
	)

	conn, err := amqp.Dial(url)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}

	_, err = ch.QueueDeclare(
		cfg.RabbitMQ.Queue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return err
	}

	Connection = conn
	Channel = ch

	return nil
}

func Close() {
	if Channel != nil {
		_ = Channel.Close()
	}

	if Connection != nil {
		_ = Connection.Close()
	}
}