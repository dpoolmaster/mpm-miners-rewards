package entity

import "time"

type TxOutbox struct {
	ID            int64
	AggregateID   int64
	AggregateType string
	EventType     string
	Payload       string
	CreatedAt     time.Time
	ProcessedAt   time.Time
	Status        string
}
