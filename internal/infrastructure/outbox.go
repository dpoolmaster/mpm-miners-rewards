package infrastructure

import "time"

// TxOutbox представляет данные для реализации Transactional Outbox
type TxOutbox struct {
	ID            int64
	AggregateID   int64
	AggregateType string
	EventType     string
	Payload       []byte
	CreatedAt     time.Time
	ProcessedAt   time.Time
	Status        string
}
