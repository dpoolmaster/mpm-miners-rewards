package consumer

import "fmt"

func (c *Consumer) BlockConsume(msg string) {
	fmt.Printf("Получено сообщение: %s\n", msg)
	c.BlockMessage = msg
}
