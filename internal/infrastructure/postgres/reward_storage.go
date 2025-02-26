package postgres

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
	"golang.org/x/net/context"

	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
	"github.com/dnsoftware/mpm-miners-rewards/internal/entity"
	"github.com/dnsoftware/mpm-miners-rewards/internal/infrastructure"
)

type RewardStorage struct {
	pool *pgxpool.Pool
}

func NewRewardStorage(dsn string) (*RewardStorage, error) {
	pool, err := pgxpool.Connect(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	storage := &RewardStorage{
		pool: pool,
	}

	return storage, nil
}

// InsertBlock добавление данных по блоку в базу
func (r *RewardStorage) InsertBlock(ctx context.Context, block entity.Block) (err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	// Сохраняем блок
	query := `
		INSERT INTO blocks (
			blockhash, server_id, coin_id, worker_id, wallet_id, is_confirmed, height, 
			from_group, to_group, nonce, difficulty, sharediff, reward,	created_at, updated_at, 
		    notation, blocktype, is_solo, total_round_diff, effort, reward_method
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18, $19, $20, $21
		) RETURNING id`

	err = tx.QueryRow(ctx, query,
		block.BlockHash, block.ServerID, block.CoinID, block.WorkerID, block.WalletID,
		block.IsConfirmed, block.Height, block.FromGroup, block.ToGroup, block.Nonce,
		block.Difficulty, block.ShareDiff, block.Reward, block.CreatedAt, block.UpdatedAt,
		block.Notation, block.BlockType, block.IsSolo, block.TotalRoundDiff, block.Effort,
		block.RewardMethod,
	).Scan(&block.ID)
	if err != nil {
		return err
	}

	// Добавляем сообщение в tx_outbox
	payload, err := json.Marshal(block)
	if err != nil {
		return err
	}

	outbox := infrastructure.TxOutbox{
		AggregateID:   block.ID,
		AggregateType: constants.OutboxBlock,
		EventType:     constants.RabbitPendingBlocks,
		Payload:       payload,
		CreatedAt:     time.Time{},
		ProcessedAt:   time.Time{},
		Status:        constants.StatusPending,
	}

	_, err = tx.Exec(
		context.Background(),
		`INSERT INTO tx_outbox (
			aggregate_id, aggregate_type, event_type, payload, created_at, processed_at, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		outbox.AggregateID, outbox.AggregateType, outbox.EventType, outbox.Payload, outbox.CreatedAt,
		outbox.ProcessedAt, outbox.Status,
	)

	if err != nil {
		return err
	}

	// Фиксируем транзакцию
	return tx.Commit(ctx)
}
