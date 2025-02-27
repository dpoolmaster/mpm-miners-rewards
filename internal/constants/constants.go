package constants

const (
	ProjectRootAnchorFile = ".env"
	AppLogFile            = "app.log"
	TestLogFile           = "test.log"
	StartConfigFilename   = "/startconf.yaml"             // название файла стартового конфига (с доступами к etcd основного конфига)
	LocalConfigPath       = "/config.yaml"                // Путь к локальному файлу конфига (сюда сохраняется удаленный конфиг)
	ServiceConfigPath     = "/service_config/services"    // Папка в etcd где хранятся конфиги микросервисов
	ServiceDiscoveryPath  = "/service_discovery/services" // Папка в etcd где хранятся текущие адреса микросервисов

	CaPath      = "/certs/ca.crt"     // путь к корневому сертификату
	PublicPath  = "/certs/client.crt" // путь к сертификату
	PrivatePath = "/certs/client.key" // путь к приватному ключу

)

// Для ServiceDiscovery
const (
	ApiBaseUrlGrpc = "grpc" // дополнительный суффикс для идентификации службы в ServiceDiscovery
	ApiBaseUrlRest = "rest" // дополнительный суффикс для идентификации службы в ServiceDiscovery

)

// Postgresql
const (
	QueryDealine = 5 // время в секундах, после которого прерывать контекст выполнения Postgresql запроса
)

const WorkerSeparator = "."      // символ разделитель имени воркера от имени кошелька
const MigrationDir = "migration" // папка с миграциями относительно корня проекта

// RabbitMQ
const (
	RabbitBlockFound         = "block_found"
	RabbitPendingBlocks      = "pending_blocks"
	RabbitBlockConfirm       = "block_confirm"
	RabbitWorkerBlockRewards = "worker_block_rewards"
)

// Transactional Outbox
const (
	OutboxBlock      = "block"
	StatusPending    = "PENDING"
	StatusProcessing = "PROCESSING"
	StatusProcessed  = "PROCESSED"
	StatusFailed     = "FAILED"
)
