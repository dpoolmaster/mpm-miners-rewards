package entity

import "time"

type Block struct {
	ID             int64
	BlockHash      string
	ServerID       string
	CoinID         int64
	WorkerID       int64
	WalletID       int64
	IsConfirmed    bool
	Height         int64
	FromGroup      int
	ToGroup        int
	Nonce          string
	Difficulty     float64
	ShareDiff      float64
	Reward         float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Notation       string
	BlockType      string
	IsSolo         bool
	TotalRoundDiff float64
	Effort         float64
	RewardMethod   string
}
