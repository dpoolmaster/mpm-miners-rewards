package block

import (
	"context"
	"log"
	"sync"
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
	consumer2 "github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/consumer"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/producer"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/ristretto"
	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
	"github.com/dnsoftware/mpm-miners-rewards/internal/infrastructure/postgres"
	"github.com/dnsoftware/mpm-miners-rewards/internal/usecase/block"
)

func TestBlockFound(t *testing.T) {
	filePath, err := logger.GetLoggerMainLogPath()
	if err != nil {
		panic("Bad logger init: " + err.Error())
	}
	logger.InitLogger(logger.LogLevelDebug, filePath)

	urls := "amqp://guest:guest@localhost:5671/,amqp://guest:guest@localhost:5672/,amqp://guest:guest@localhost:5673/"
	queName := "block_found_test"

	publisher, err := producer.NewPublisher(urls)
	require.NoError(t, err)
	defer publisher.Close()

	gen, err := NewBlockDataGenerator(publisher)
	require.NoError(t, err)

	basePath, err := utils.GetProjectRoot(constants.ProjectRootAnchorFile)
	if err != nil {
		log.Fatalf("GetProjectRoot failed: %s", err.Error())
	}
	configFile := basePath + "/config_test.yaml"
	envFile := basePath + "/.env"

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

	// Подключение к Postgresql
	rewardStorage, err := postgres.NewRewardStorage(cfg.Postgres.DSN)
	require.NoError(t, err)

	usecase := block.NewRewardUseCase(rewardStorage, minerStorage, coinStorage, cacheMiner, cacheCoin)

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		gen.GenerateBlockQueue(queName, 10, 200)
		wg.Done()
	}()

	consumer, err := consumer2.NewConsumer(urls, queName, usecase)
	if err != nil {
		log.Fatalf("Ошибка при создании подписчика: %v", err)
	}
	defer consumer.Close()

	go func() {
		err = consumer.ConsumeMessages()
		assert.NoError(t, err)

		time.Sleep(5 * time.Second)
		wg.Done()
	}()

	wg.Wait()

}
