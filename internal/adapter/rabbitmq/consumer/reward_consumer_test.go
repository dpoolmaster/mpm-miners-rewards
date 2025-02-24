package consumer

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/dnsoftware/mpm-miners-processor/pkg/certmanager"
	jwtauth "github.com/dnsoftware/mpm-miners-processor/pkg/jwt"
	"github.com/dnsoftware/mpm-shares-processor/pkg/logger"
	"github.com/dnsoftware/mpm-shares-processor/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/dnsoftware/mpm-miners-rewards/config"
	pb "github.com/dnsoftware/mpm-miners-rewards/internal/adapter/grpc"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/producer"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/ristretto"
	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
	"github.com/dnsoftware/mpm-miners-rewards/internal/usecase/block"
)

func TestConsumer(t *testing.T) {

	urls := "amqp://guest:guest@localhost:5671/,amqp://guest:guest@localhost:5672/,amqp://guest:guest@localhost:5673/"
	queue := "hello_quorum"
	message := "Hello, RabbitMQ"

	// Создаем новый издатель для RabbitMQ
	publisher, err := producer.NewPublisher(urls)
	require.NoError(t, err)
	defer publisher.Close()

	// Отправляем сообщение в очередь
	err = publisher.SendMessage(queue, message)
	require.NoError(t, err)

	/********** Подготовка usecase **********/
	ctx := context.Background()
	_ = ctx

	filePath, err := logger.GetLoggerTestLogPath()
	require.NoError(t, err)
	logger.InitLogger(logger.LogLevelDebug, filePath)

	basePath, err := utils.GetProjectRoot(constants.ProjectRootAnchorFile)
	if err != nil {
		log.Fatalf("GetProjectRoot failed: %s", err.Error())
	}
	configFile := basePath + "/config.yaml"
	envFile := basePath + "/.env_example"

	cfg, err := config.New(configFile, envFile)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	jwt := jwtauth.NewJWTServiceSymmetric(cfg.Auth.JWTServiceName, cfg.Auth.JWTValidServices, cfg.Auth.JWTSecret, 60)

	// Полномочия для TLS соединения
	certMan, err := certmanager.NewCertManager(basePath + "/certs")
	clientCreds, err := certMan.GetClientCredentials()

	conn, err := grpc.DialContext(ctx,
		cfg.GRPC.CoinTarget, // Адрес:порт
		//grpc.WithTransportCredentials(insecure.NewCredentials()), // Отключаем TLS
		grpc.WithTransportCredentials(*clientCreds), // Включаем TLS
		grpc.WithUnaryInterceptor(jwt.GetClientInterceptor()),
	)
	require.NoError(t, err)

	// Ristretto кэш
	cacheCoin, err := ristretto.NewRistrettoCoinStorage()
	require.NoError(t, err)

	cacheMiner, err := ristretto.NewRistrettoMinerStorage()
	require.NoError(t, err)

	// remote API miners processor
	coinStorage, err := pb.NewCoinStorage(conn)
	require.NoError(t, err)

	minerStorage, err := pb.NewMinerStorage(conn)
	require.NoError(t, err)

	usecase := block.NewRewardUseCase(minerStorage, coinStorage, cacheMiner, cacheCoin)

	// Создаем подписчика (подключаемся к существующей очереди)
	consumer, err := NewConsumer(urls, queue, usecase)
	if err != nil {
		log.Fatalf("Ошибка при создании подписчика: %v", err)
	}
	defer consumer.Close()

	err = consumer.ConsumeMessages()
	assert.NoError(t, err)

	time.Sleep(2 * time.Second)

}
