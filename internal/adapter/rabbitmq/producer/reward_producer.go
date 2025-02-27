package producer

import (
	"fmt"
	"strings"

	"github.com/rabbitmq/amqp091-go"
)

// Publisher структура для работы с RabbitMQ
type Publisher struct {
	conn *amqp091.Connection
	ch   *amqp091.Channel
}

// NewPublisher создает нового издателя
func NewPublisher(urls string) (*Publisher, error) {

	rabbitURLs := strings.Split(urls, ",")

	conn, err := ConnectRabbitMQ(rabbitURLs)
	if err != nil {
		return nil, err
	}

	// Создание канала
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &Publisher{
		conn: conn,
		ch:   ch,
	}, nil
}

func ConnectRabbitMQ(urls []string) (*amqp091.Connection, error) {
	for _, url := range urls {
		conn, err := amqp091.Dial(url)
		if err == nil {
			return conn, nil
		}
	}

	return nil, fmt.Errorf("cluster connection error")
}

// Close закрывает соединение и канал
func (p *Publisher) Close() {
	if p.ch != nil {
		p.ch.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}

// SendMessage отправляет сообщение в очередь
func (p *Publisher) SendMessage(queueName, message string) error {

	args := amqp091.Table{
		"x-queue-type": "quorum",
	}

	// Объявляем очередь
	_, err := p.ch.QueueDeclare(
		queueName, // Имя очереди
		true,      // Персистентная очередь
		false,     // Очередь не будет удалена после завершения работы
		false,     // Очередь не эксклюзивна
		false,     // Очередь не будет автоматически удалена
		args,      // Дополнительные параметры
	)
	if err != nil {
		return err
	}

	// Отправляем сообщение в очередь
	err = p.ch.Publish(
		"",        // Обменник (по умолчанию)
		queueName, // Имя очереди
		false,     // Не обязательный флаг
		false,     // Не обязательный флаг
		amqp091.Publishing{
			ContentType:  "text/plain",
			Body:         []byte(message),
			DeliveryMode: amqp091.Persistent,
		},
	)
	return err
}
