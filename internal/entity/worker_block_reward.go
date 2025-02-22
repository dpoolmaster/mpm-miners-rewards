package entity

import "time"

type WorkerBlockReward struct {
	ID        int64
	ServerID  string
	CoinID    int64
	BlockID   int64
	WalletID  int64
	WorkerID  int64
	Amount    float64
	Percent   float64
	CreatedAt time.Time
}
