package block

import "fmt"

func (c *RewardUseCase) BlockProcess(blockData string) {
	fmt.Printf("Получено сообщение: %s\n", blockData)
}
