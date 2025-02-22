package config

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"gopkg.in/yaml.v2"
)

type App struct {
	AppID                string
	Name                 string            `yaml:"app_name" envconfig:"APP_NAME"    required:"false"`
	Version              string            `yaml:"app_version" envconfig:"APP_VERSION" required:"false"`
	Dependencies         []string          `yaml:"dependencies"` // Зависимости от других микросервисов (будет ожидать их запуска, отслеживание через Service Discovery)
	ServiceDiscoveryList map[string]string // список текущих сервисов из Service Discovery
}

type ApiBaseUrls struct {
	Grps string `yaml:"grpc"` // host:port для доступа к gRPC API (пустая строка, если нет)
	Rest string `yaml:"rest"` // host:port для доступа к REST API (пустая строка, если нет)
}

type GRPCConfig struct {
	CoinTarget  string `yaml:"coin_target" envconfig:"GRPC_COIN_TARGET" required:"false"`   // ServiceDiscovery ID для адреса сервиса справочника монет
	MinerTarget string `yaml:"miner_target" envconfig:"GRPC_MINER_TARGET" required:"false"` // ServiceDiscovery ID для адреса сервиса работы с майнерами/воркерами
}

type AuthConfig struct {
	JWTServiceName   string   `yaml:"jwt_service_name" envconfig:"JWT_SERVICE_NAME" required:"false"`          // Название сервиса (для сверки с JWTValidServices при авторизаии)
	JWTSecret        string   `yaml:"jwt_secret" envconfig:"AUTH_JWT_SECRET" required:"false"`                 // JWT секрет
	JWTValidServices []string `yaml:"jwt_valid_services" envconfig:"AUTH_JWT_VALID_SERVICES" required:"false"` // список микросервисов (через запятую), которым разрешен доступ
}

type OtelConfig struct {
	Endpoint           string        `yaml:"endpoint"`
	BatchTimeout       time.Duration `yaml:"batch_timeout"`         // таймоут отправки телеметрических пакетов в секундах
	MaxExportBatchSize int           `yaml:"max_export_batch_size"` // максимальное кол-во сообщений в пакете
	MaxQueueSize       int           `yaml:"max_queue_size"`        // максимум спанов в очереди
}

type Etcd struct {
	Endpoints string
	Username  string
	Password  string
}

type Postgresql struct {
	DSN string `yaml:"dsn"`
}

type Config struct {
	App         App         `yaml:"application"`
	ApiBaseUrls ApiBaseUrls `yaml:"api_base_urls"`
	EtcdConfig  Etcd
	GRPC        GRPCConfig `yaml:"grpc"`
	Auth        AuthConfig `yaml:"auth"`
	Otel        OtelConfig `yaml:"otel"`
	Postgres    Postgresql `yaml:"postgresql"`
}

func New(filePath string, envFile string) (Config, error) {
	var config Config
	var err error

	config.App.ServiceDiscoveryList = make(map[string]string)

	// 1. Читаем из config.yaml.
	file, err := os.Open(filePath)
	if err == nil {
		defer file.Close()
		decoder := yaml.NewDecoder(file)
		if decodeErr := decoder.Decode(&config); decodeErr != nil {
			return config, fmt.Errorf("Ошибка при чтении config.yaml: %v", decodeErr)
		}
	} else {
		log.Printf("config.yaml не найден, используются значения по умолчанию: %v", err)
	}

	// 2.1 Загрузка переменных окружения из .env
	err = godotenv.Load(envFile)
	if err != nil {
		return config, fmt.Errorf("godotenv.Load: %w", err)
	}

	// 2.2 Переопределяем переменные, полученные из конфиг файла
	err = envconfig.Process("", &config)
	if err != nil {
		return config, fmt.Errorf("envconfig.Process: %w", err)
	}

	// 3. Чтение параметров командной строки
	// Регистрируем флаги
	// ...

	// Устанавливаем тестовые аргументы
	// ...

	flag.Parse()

	// для каждого аргумента проверяем не пустой ли он, и если не пустой - переопределяем переменную конфига
	// ...

	return config, nil
}
