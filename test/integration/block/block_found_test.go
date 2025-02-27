package block

import (
	"context"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dnsoftware/mpm-miners-processor/pkg/certmanager"
	jwtauth "github.com/dnsoftware/mpm-miners-processor/pkg/jwt"
	"github.com/dnsoftware/mpm-shares-processor/pkg/logger"
	"github.com/dnsoftware/mpm-shares-processor/pkg/utils"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/dnsoftware/mpm-miners-rewards/config"
	pb "github.com/dnsoftware/mpm-miners-rewards/internal/adapter/grpc"
	consumer2 "github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/consumer"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/rabbitmq/producer"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/ristretto"
	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
	"github.com/dnsoftware/mpm-miners-rewards/internal/infrastructure/outbox"
	"github.com/dnsoftware/mpm-miners-rewards/internal/infrastructure/postgres"
	"github.com/dnsoftware/mpm-miners-rewards/internal/usecase/block"
)

// Тестируем обработку данных по найденному блоку: добавление данных по блоку в базу
// и использование паттерна Transactional Outbox для отправки сообщения в очередь RabbitMQ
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

	wg.Add(3)

	go func() {
		gen.GenerateBlockQueue(queName, 10, 200)
		wg.Done()
	}()

	// Запускаем обработчик Outbox
	pool, err := pgxpool.Connect(context.Background(), cfg.Postgres.DSN)
	require.NoError(t, err)

	rabbitURLs := strings.Split(urls, ",")
	rabbitMQ, err := producer.ConnectRabbitMQ(rabbitURLs)
	require.NoError(t, err)

	// Создаем канал
	ch, err := rabbitMQ.Channel()
	require.NoError(t, err)
	defer ch.Close()

	// Создаем очередь
	queueName := constants.RabbitPendingBlocks
	_, err = ch.QueueDeclare(
		queueName, // Имя очереди
		true,      // Durable (устойчивая, сохраняется после перезапуска)
		false,     // AutoDelete (удаляется, если нет подписчиков)
		false,     // Exclusive (только для текущего соединения)
		false,     // NoWait (не ждем ответа от сервера)
		nil,       // Arguments (доп. параметры, например, TTL сообщений)
	)
	require.NoError(t, err)

	outboxProcessor := outbox.NewOutboxProcessor(pool, rabbitMQ)
	// выставили 10 секунд, чтобы прервать бесконечный цикл и тест завершился (возможен вывод сообщения об ошибке: Ошибка начала транзакции processOutbox: context deadline exceeded)
	ctxOut, cancelOut := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelOut()
	go func() {
		outboxProcessor.Start(ctxOut)
		wg.Done()
	}()

	// Подписчик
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

	// Запускаем ретраи каждые 3 секунд
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			log.Println("Запуск ретрая зависших сообщений...")
			err := outboxProcessor.RetryFailedMessages(context.Background())
			if err != nil {
				log.Println("Ошибка при ретрае сообщений:", err)
			}
		}
	}()

	wg.Wait()

}
