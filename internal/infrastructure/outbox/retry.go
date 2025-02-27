package outbox

import (
	"context"
	"fmt"

	"github.com/dnsoftware/mpm-shares-processor/pkg/logger"
	"github.com/rabbitmq/amqp091-go"

	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
)

// RetryFailedMessages обрабатывает зависшие события со статусом PROCESSING
func (p *OutboxProcessor) RetryFailedMessages(ctx context.Context) error {
	rows, err := p.pool.Query(ctx, `
        SELECT id, payload 
        FROM tx_outbox 
        WHERE status = 'PROCESSING' 
        AND processed_at < NOW() - INTERVAL '5 minutes'
        LIMIT 10 FOR UPDATE SKIP LOCKED
    `)
	if err != nil {
		return err
	}
	defer rows.Close()

	type Event struct {
		ID   int64
		Body []byte
	}

	var retryEvents []Event

	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.Body); err != nil {
			logger.Log().Error("Ошибка чтения строки: " + err.Error())
			continue
		}
		retryEvents = append(retryEvents, event)
	}

	channel, err := p.rabbit.Channel()
	if err != nil {
		return fmt.Errorf("RetryFailedMessages: Ошибка открытия канала RabbitMQ: " + err.Error())
	}
	defer channel.Close()

	for _, event := range retryEvents {
		fmt.Println(string(event.Body))
		err = channel.Publish(
			"", constants.RabbitPendingBlocks, true, false, amqp091.Publishing{
				ContentType: "application/json",
				Body:        event.Body,
			})
		if err != nil {
			logger.Log().Error("Ошибка повторной отправки в RabbitMQ: " + err.Error())
			continue
		}

		_, err = p.pool.Exec(ctx, `UPDATE tx_outbox SET status = 'PROCESSED', processed_at = NOW() WHERE id = $1`, event.ID)
		if err != nil {
			logger.Log().Error("Ошибка обновления статуса: " + err.Error())
		}
	}

	return nil
}
