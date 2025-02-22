package consumer

import (
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/producer"
)

func TestConsumer(t *testing.T) {

	urls := "amqp://guest:guest@localhost:5671/,amqp://guest:guest@localhost:5672/,amqp://guest:guest@localhost:5673/"
	queue := "hello_quorum"
	message := "Hello, RabbitMQ"

	// Создаем новый издатель для RabbitMQ
	publisher, err := producer.NewPublisher(urls)
	require.NoError(t, err)
	defer publisher.Close()

	// Отправляем сообщение в очередь
	err = publisher.SendMessage(queue, message)
	require.NoError(t, err)

	// Создаем подписчика (подключаемся к существующей очереди)
	consumer, err := NewConsumer(urls, queue)
	if err != nil {
		log.Fatalf("Ошибка при создании подписчика: %v", err)
	}
	defer consumer.Close()

	err = consumer.ConsumeMessages(consumer.BlockConsume)
	assert.NoError(t, err)

	time.Sleep(2 * time.Second)

	// Проверяем, что сообщение сохранилось в структуре
	assert.Equal(t, message, consumer.BlockMessage, "Сообщение должно совпадать")

}
