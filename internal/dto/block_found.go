package dto

// BlockFoundDTO Найденный блок
type BlockFoundDTO struct {
	Uuid         string `json:"uuid"`        // уникальный идентификатор
	BlockType    string `json:"blockType"`   // share_found
	ServerId     string `json:"serverId"`    // идентификатор пул-сервера (типа ALEPH-1 и т.п.)
	CoinSymbol   string `json:"coinSymbol"`  // идентификатор монеты
	Workerfull   string `json:"workerfull"`  // полный идентификатор воркера
	IsConfirmed  bool   `json:"isConfirmed"` // подтвержден?
	Height       int64  `json:"height"`      // высота блока
	FromGroup    uint32 `json:"fromGroup"`
	ToGroup      uint32 `json:"toGroup"`
	Nonce        string `json:"nonce"`        // nonce
	Blockhash    string `json:"blockhash"`    // хеш блока
	Difficulty   string `json:"difficulty"`   // сложность майнера
	Sharedif     string `json:"sharedif"`     // сложность блока реальная
	Reward       string `json:"reward"`       // награда за блок
	CreatedAt    int64  `json:"createdAt"`    // время когда создана, в миллисекундах
	UpdatedAt    int64  `json:"updatedAt"`    // время когда изменена, в миллисекундах
	IsSolo       bool   `json:"isSolo"`       // соло режим
	RewardMethod string `json:"rewardMethod"` // метод начисления вознаграждения
}
