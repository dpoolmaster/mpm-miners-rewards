package block

import (
	"context"

	"github.com/dnsoftware/mpm-miners-rewards/internal/entity"
)

// MinerStorage получение данных майнеров (кошельков) и воркеров из удаленных справочников по gRPC
type MinerStorage interface {
	CreateWallet(ctx context.Context, wallet entity.Wallet) (int64, error)
	CreateWorker(ctx context.Context, worker entity.Worker) (int64, error)
	GetWalletIDByName(ctx context.Context, wallet string, coinID int64, rewardMethod string) (int64, error) // 0 - если не найден
	GetWorkerIDByName(ctx context.Context, worker string, coinID int64, rewardMethod string) (int64, error) // 0 - если не найден
}

// CoinStorage работа с данными о монете из хранилища gRPC
// Метода сохранения в базу нет, потому что подразумевается что база уже заполнена
type CoinStorage interface {
	// GetCoinIDByName получение кода монеты в базе по буквенному коду (ALPH, KAS и т.д.), если не найдено - возвращаем ошибку
	GetCoinIDByName(ctx context.Context, coin string) (int64, error)
}

// MinerCache работа с кэшированными данными майнеров
type MinerCache interface {
	CreateWallet(wallet entity.Wallet) (int64, error)
	CreateWorker(worker entity.Worker) (int64, error)
	GetWalletIDByName(wallet string, coinID int64, rewardMethod string) (int64, error) // 0 - если не найден
	GetWorkerIDByName(worker string, coinID int64, rewardMethod string) (int64, error) // 0 - если не найден
}

// CoinCache работа с кэшированными данными о монете
type CoinCache interface {
	CreateCoin(key string, value int64) (int64, error) // занесение кода монеты в кэш
	GetCoinIDByName(coin string) (int64, error)        // получение кода монеты из кэша по буквенному коду (ALPH, KAS и т.д.)
}

type RewardStorage interface {
	InsertBlock(ctx context.Context, block entity.Block) (err error)
}

type RewardUseCase struct {
	rewardStorage RewardStorage
	minerStorage  MinerStorage // персистентная база (Postgresql)
	coinStorage   CoinStorage  // персистентная база (Postgresql)
	minerCache    MinerCache   // кэш в оперативной памяти для майнеров
	coinCache     CoinCache    // кэш в оперативной памяти для монет
}

func NewRewardUseCase(r RewardStorage, m MinerStorage, c CoinStorage, mc MinerCache, cc CoinCache) *RewardUseCase {
	return &RewardUseCase{
		rewardStorage: r,
		minerStorage:  m,
		coinStorage:   c,
		minerCache:    mc,
		coinCache:     cc,
	}
}
