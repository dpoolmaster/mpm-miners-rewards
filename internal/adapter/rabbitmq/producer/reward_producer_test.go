package producer

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProducer(t *testing.T) {
	// Создаем новый издатель для RabbitMQ
	publisher, err := NewPublisher("amqp://guest:guest@localhost:5671/,amqp://guest:guest@localhost:5672/,amqp://guest:guest@localhost:5673/")
	require.NoError(t, err)
	defer publisher.Close()

	// Отправляем сообщение в очередь
	message := "Hello, RabbitMQ with amqp091-go!"
	err = publisher.SendMessage("hello_quorum", message)
	require.NoError(t, err)
}
