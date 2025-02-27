package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/dnsoftware/mpm-shares-processor/pkg/logger"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/rabbitmq/amqp091-go"

	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
)

type OutboxProcessor struct {
	pool   *pgxpool.Pool
	rabbit *amqp091.Connection
}

func NewOutboxProcessor(pool *pgxpool.Pool, rabbitMQ *amqp091.Connection) *OutboxProcessor {
	return &OutboxProcessor{pool: pool, rabbit: rabbitMQ}
}

func (p *OutboxProcessor) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second) // Запуск каждые 5 секунд
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := p.processOutbox(ctx)
			if err != nil {
				logger.Log().Error("processOutbox error: " + err.Error())
			}
		case <-ctx.Done():
			return
		}
	}
}

// processOutbox - использование паттерна Transactional Outbox для отправки сообщения в очередь RabbitMQ
// использовать вместе с ретраем для обработки записей в статусе PROCESSING
func (p *OutboxProcessor) processOutbox(ctx context.Context) (err error) {
	fmt.Println("process outbox start")

	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("Ошибка начала транзакции processOutbox: " + err.Error())
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx) // Выполнить откат в случае ошибки
		}
	}()

	// 1 Получаем PENDING события
	// FOR UPDATE SKIP LOCKED - Это ключевая часть запроса, которая предотвращает гонку потоков (race condition).
	// FOR UPDATE - Блокирует выбранные строки для других транзакций.
	// Другие потоки не смогут выбрать эти же строки до завершения текущей транзакции.
	// Если вторая транзакция попытается выбрать уже заблокированные строки — она будет ждать их освобождения.
	// SKIP LOCKED -  Пропускает уже заблокированные строки и берет следующие доступные.
	// Другие потоки не будут ждать разблокировки строк — они просто получат следующие доступные записи.
	// Это позволяет распределить нагрузку между конкурентными процессами.
	rows, err := tx.Query(ctx,
		`SELECT id, aggregate_id, aggregate_type, event_type, payload 
				FROM tx_outbox 
				WHERE status = 'PENDING' 
				LIMIT 10 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return fmt.Errorf("Ошибка выборки событий из Outbox: " + err.Error())
	}
	defer rows.Close()

	var eventsToSend []struct {
		ID    int64
		Event amqp091.Publishing
	}

	var idsToMarkProcessing []int64

	channel, err := p.rabbit.Channel()
	if err != nil {
		return fmt.Errorf("Ошибка открытия канала RabbitMQ: " + err.Error())
	}
	defer channel.Close()

	//// Включаем подтверждения
	//err = channel.Confirm(false) // Включаем подтверждения с параметром false
	//if err != nil {
	//	return fmt.Errorf("Ошибка при активации confirm mode: " + err.Error())
	//}

	for rows.Next() {
		var id int64
		var aggregateID int64
		var aggregateType, eventType string
		var payload []byte

		if err := rows.Scan(&id, &aggregateID, &aggregateType, &eventType, &payload); err != nil {
			logger.Log().Error("ошибка чтения строки: " + err.Error())
			continue
		}

		// Добавляем в очередь отправки
		eventsToSend = append(eventsToSend, struct {
			ID    int64
			Event amqp091.Publishing
		}{
			ID: id,
			Event: amqp091.Publishing{
				ContentType: "application/json",
				Body:        payload,
			},
		})

		idsToMarkProcessing = append(idsToMarkProcessing, id)
	}

	// 2 Обновляем статус только выбранных событий на `PROCESSING`
	if len(idsToMarkProcessing) > 0 {
		_, err = tx.Exec(ctx, `
        UPDATE tx_outbox 
        SET status = 'PROCESSING', processed_at = NOW() 
        WHERE id = ANY($1)`, idsToMarkProcessing)
		if err != nil {
			logger.Log().Error("Ошибка обновления статусов: " + err.Error())
			return fmt.Errorf("Ошибка обновления статусов: " + err.Error())
		}
	}

	// 3️Коммитим транзакцию
	err = tx.Commit(ctx)
	if err != nil {
		logger.Log().Error("Ошибка при коммите: " + err.Error())
		return fmt.Errorf("Ошибка при коммите: " + err.Error())
	}

	// 4️Отправляем события в RabbitMQ
	for _, event := range eventsToSend {
		err = channel.Publish(
			"", constants.RabbitPendingBlocks, true, false, event.Event,
		)

		if err != nil {
			logger.Log().Error("Ошибка отправки в RabbitMQ: " + err.Error())
			// Если ошибка, НЕ обновляем статус (ретрай обработает позже)
			continue
		}

		// 5 Если отправка успешна, обновляем статус на PROCESSED
		_, err = p.pool.Exec(ctx, `UPDATE tx_outbox SET status = 'PROCESSED', processed_at = NOW() WHERE id = $1`, event.ID)
		if err != nil {
			logger.Log().Error("Ошибка обновления статуса: " + err.Error())
			continue
		}
	}

	return nil
}
