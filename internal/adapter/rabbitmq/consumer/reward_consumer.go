package consumer

import (
	"fmt"
	"strings"

	"github.com/rabbitmq/amqp091-go"
)

type BlockProcessor interface {
	BlockProcess(blockData string)
}

// Consumer - структура подписчика
type Consumer struct {
	conn           *amqp091.Connection
	channel        *amqp091.Channel
	queue          string
	BlockProcessor BlockProcessor
}

// NewConsumer - создание нового подписчика
func NewConsumer(urls, queueName string, blockProcessor BlockProcessor) (*Consumer, error) {
	rabbitURLs := strings.Split(urls, ",")

	conn, err := connectRabbitMQ(rabbitURLs)
	if err != nil {
		return nil, err
	}

	// Создание канала
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("не удалось открыть канал: %v", err)
	}

	return &Consumer{
		conn:           conn,
		channel:        ch,
		queue:          queueName,
		BlockProcessor: blockProcessor,
	}, nil
}

func connectRabbitMQ(urls []string) (*amqp091.Connection, error) {
	for _, url := range urls {
		conn, err := amqp091.Dial(url)
		if err == nil {
			return conn, nil
		}
	}

	return nil, fmt.Errorf("cluster connection error")
}

// ConsumeMessages - функция для подписки и обработки сообщений
func (c *Consumer) ConsumeMessages() error {
	// Подписка на очередь
	msgs, err := c.channel.Consume(
		c.queue,
		"",
		true,  // Auto-ack (авто-подтверждение)
		false, // Exclusive
		false, // No-local
		false, // No-wait
		nil,   // Arguments
	)
	if err != nil {
		return fmt.Errorf("ошибка при подписке на очередь: %v", err)
	}

	// Обработка сообщений в горутине
	go func() {
		for msg := range msgs {
			c.BlockProcessor.BlockProcess(string(msg.Body))
		}
	}()

	return nil
}

// Close - закрытие соединения с RabbitMQ
func (c *Consumer) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
