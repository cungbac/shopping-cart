package rabbitmq

import (
	"context"

	"example.com/shopping-cart/internal/utils"
	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMQService struct {
	connection *amqp.Connection
	channel    *amqp.Channel
}

func NewRabbitMQService(amqpURL string) (RabbitMQService, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, utils.WrapError("Failed to connect to RabbitMQ", utils.ErrCodeInternal, err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, utils.WrapError("Failed to open RabbitMQ channel", utils.ErrCodeInternal, err)
	}

	return &rabbitMQService{
		connection: conn,
		channel:    ch,
	}, nil
}

func (rb *rabbitMQService) Publish(ctx context.Context, queue string, email any) {

}

func (rb *rabbitMQService) Consume(ctx context.Context, queue string, handler func([]byte) error) {

}

func (rb *rabbitMQService) Close() error {
	if rb.channel != nil {
		if err := rb.channel.Close(); err != nil {
			return err
		}

		if err := rb.connection.Close(); err != nil {
			return err
		}
	}

	return nil
}
