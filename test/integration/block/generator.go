package block

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/producer"
	"github.com/dnsoftware/mpm-miners-rewards/internal/dto"
)

type BlockDataGenerator struct {
	pub *producer.Publisher
}

func NewBlockDataGenerator(pub *producer.Publisher) (*BlockDataGenerator, error) {
	publisher := &BlockDataGenerator{
		pub: pub,
	}

	return publisher, nil
}

// GenerateBlockQueue - генерация сообщений в очередь с данными блоков
// queueName - название очереди
// count - кол-во элементов для добавления
// delay - задержка между добавлениями в миллисекундах
func (b *BlockDataGenerator) GenerateBlockQueue(queueName string, count int, delay time.Duration) {

	for i := 0; i < count; i++ {

		message := dto.BlockFoundDTO{
			Uuid:         uuid.New().String(),
			BlockType:    "block_found",
			ServerId:     "ALPH_FIRST_RU",
			CoinSymbol:   "ALPH",
			Workerfull:   "testworker.full",
			IsConfirmed:  false,
			Height:       int64(i + 1000),
			FromGroup:    0,
			ToGroup:      0,
			Nonce:        "adf23gha",
			Blockhash:    "00000026284b61478107ac75c15ff3f9d08b72da700a187832f80a0566ea97c0",
			Difficulty:   "0.0089410000",
			Sharedif:     "5.1467700000",
			Reward:       "1.0000000000",
			CreatedAt:    time.Now().UnixMicro(),
			UpdatedAt:    time.Now().UnixMicro(),
			IsSolo:       false,
			RewardMethod: "PPLNS",
		}

		m, _ := json.Marshal(message)

		b.pub.SendMessage(queueName, string(m))
		time.Sleep(delay * time.Millisecond)
	}
}
