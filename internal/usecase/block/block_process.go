package block

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/dnsoftware/mpm-miners-rewards/internal/dto"
	"github.com/dnsoftware/mpm-miners-rewards/internal/entity"
)

func (c *RewardUseCase) BlockProcess(blockData string) error {
	var blockFoundDTO dto.BlockFoundDTO
	ctxTimeout := 5 * time.Second

	err := json.Unmarshal([]byte(blockData), &blockFoundDTO)
	if err != nil {
		return fmt.Errorf("BlockProcess error: " + err.Error())
	}

	coinID, err := c.coinCache.GetCoinIDByName(blockFoundDTO.CoinSymbol)
	if err != nil {
		return fmt.Errorf("GetCoinIDByName error: " + err.Error())
	}
	if coinID == 0 { // в кэше нет
		ctxCoin, cancel := context.WithTimeout(context.Background(), ctxTimeout)
		defer cancel()
		coinID, err = c.coinStorage.GetCoinIDByName(ctxCoin, blockFoundDTO.CoinSymbol)
		if err != nil {
			return fmt.Errorf("GetCoinIDByName error: " + err.Error())
		}
		if coinID == 0 { // в базе нет
			return fmt.Errorf("coinID must be greater then 0")
		}

		coinID, err = c.coinCache.CreateCoin(blockFoundDTO.CoinSymbol, coinID) // кешируем
		if err != nil {
			return fmt.Errorf("CreateCoin error: " + err.Error())
		}
		if coinID == 0 { // в кеше должна быть уже
			return fmt.Errorf("coinID in cache must be greater then 0")
		}

	}

	//*** получение кода майнера(кошелька) в базе
	walletName := WalletFromWorkerfull(blockFoundDTO.Workerfull)

	ctxWallet, cancelWallet := context.WithTimeout(context.Background(), ctxTimeout)
	defer cancelWallet()

	// Запрашиваем данные майнера из кеша
	walletID, err := c.minerCache.GetWalletIDByName(walletName, coinID, blockFoundDTO.RewardMethod)
	if err != nil {
		return fmt.Errorf("GetWalletIDByName cache error: " + err.Error())
	}
	if walletID == 0 { // нет в кеше
		walletID, err = c.minerStorage.GetWalletIDByName(ctxWallet, walletName, coinID, blockFoundDTO.RewardMethod)
		if err != nil {
			return fmt.Errorf("GetWalletIDByName storage error: " + err.Error())
		}

		walletEntity := entity.Wallet{
			ID:           walletID,
			CoinID:       coinID,
			Name:         walletName,
			IsSolo:       blockFoundDTO.IsSolo,
			RewardMethod: blockFoundDTO.RewardMethod,
		}

		if walletID == 0 { // нет в базе
			walletID, err = c.minerStorage.CreateWallet(ctxWallet, walletEntity)
			if err != nil {
				return fmt.Errorf("CreateWallet error: " + err.Error())
			}
			walletEntity.ID = walletID
		}

		walletID, err = c.minerCache.CreateWallet(walletEntity)
	}

	//*** получение кода воркера в базе
	workerName := WorkerFromWorkerfull(blockFoundDTO.Workerfull)

	ctxWorker, cancelWorker := context.WithTimeout(context.Background(), ctxTimeout)
	defer cancelWorker()

	// Запрашиваем данные воркера из кеша
	workerID, err := c.minerCache.GetWorkerIDByName(blockFoundDTO.Workerfull, coinID, blockFoundDTO.RewardMethod)
	if err != nil {
		return fmt.Errorf("GetWorkerIDByName cache error: " + err.Error())
	}
	if workerID == 0 { // нет в кеше
		workerID, err = c.minerStorage.GetWorkerIDByName(ctxWorker, blockFoundDTO.Workerfull, coinID, blockFoundDTO.RewardMethod)
		if err != nil {
			return fmt.Errorf("GetWorkerIDByName storage error: " + err.Error())
		}

		if walletID == 0 { // нет в базе
			return fmt.Errorf("GetWorkerIDByName is not in the database: " + err.Error())
		}

		workerEntity := entity.Worker{
			ID:           workerID,
			CoinID:       coinID,
			Workerfull:   blockFoundDTO.Workerfull,
			Wallet:       walletName,
			Worker:       workerName,
			ServerID:     blockFoundDTO.ServerId,
			IsSolo:       blockFoundDTO.IsSolo,
			RewardMethod: blockFoundDTO.RewardMethod,
		}

		if workerID == 0 { // нет в базе
			workerID, err = c.minerStorage.CreateWorker(ctxWorker, workerEntity)
			if err != nil {
				return fmt.Errorf("GetWorkerIDByName CreateWorker error: " + err.Error())
			}
			workerEntity.ID = workerID
		}

		workerID, err = c.minerCache.CreateWorker(workerEntity)
		if err != nil {
			return fmt.Errorf("minerCache.CreateWorker error: " + err.Error())
		}
	}

	// Формируем данные блока для вставки в базу
	difficulty, err := strconv.ParseFloat(blockFoundDTO.Difficulty, 64)
	if err != nil {
		return fmt.Errorf("Ошибка конверсии blockFoundDTO.Difficulty: " + err.Error())
	}

	sharedif, err := strconv.ParseFloat(blockFoundDTO.Sharedif, 64)
	if err != nil {
		return fmt.Errorf("Ошибка конверсии blockFoundDTO.Sharedif: " + err.Error())
	}

	reward, err := strconv.ParseFloat(blockFoundDTO.Reward, 64)
	if err != nil {
		return fmt.Errorf("Ошибка конверсии blockFoundDTO.Reward: " + err.Error())
	}

	block := entity.Block{
		ID:             0,
		BlockHash:      blockFoundDTO.Blockhash,
		ServerID:       blockFoundDTO.ServerId,
		CoinID:         coinID,
		WorkerID:       workerID,
		WalletID:       walletID,
		IsConfirmed:    false,
		Height:         blockFoundDTO.Height,
		FromGroup:      int(blockFoundDTO.FromGroup),
		ToGroup:        int(blockFoundDTO.ToGroup),
		Nonce:          blockFoundDTO.Nonce,
		Difficulty:     difficulty,
		ShareDiff:      sharedif,
		Reward:         reward,
		CreatedAt:      time.UnixMicro(blockFoundDTO.CreatedAt),
		UpdatedAt:      time.UnixMicro(blockFoundDTO.UpdatedAt),
		Notation:       "",
		BlockType:      blockFoundDTO.BlockType,
		IsSolo:         false,
		TotalRoundDiff: 0,
		Effort:         0,
		RewardMethod:   blockFoundDTO.RewardMethod,
	}

	ctxReward, cancelReward := context.WithTimeout(context.Background(), ctxTimeout)
	defer cancelReward()

	err = c.rewardStorage.InsertBlock(ctxReward, block)
	if err != nil {
		return fmt.Errorf("InsertBlock error: " + err.Error())
	}

	fmt.Printf("Получено сообщение: %s\n", blockData)

	return nil
}
