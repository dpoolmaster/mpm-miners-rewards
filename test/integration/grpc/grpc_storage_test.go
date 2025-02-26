package grpc

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/dnsoftware/mpm-miners-processor/pkg/certmanager"
	jwtauth "github.com/dnsoftware/mpm-miners-processor/pkg/jwt"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/dnsoftware/mpm-shares-processor/pkg/utils"

	"github.com/dnsoftware/mpm-miners-rewards/config"

	pb "github.com/dnsoftware/mpm-miners-rewards/internal/adapter/grpc"
	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
)

// Должен быть запущен сторонний микросервис к которому идут запросы от тестируемого клиента
func TestGRPCStorageTest(t *testing.T) {

	basePath, err := utils.GetProjectRoot(constants.ProjectRootAnchorFile)
	if err != nil {
		log.Fatalf("GetProjectRoot failed: %s", err.Error())
	}
	configFile := basePath + "/config_test.yaml"
	envFile := basePath + "/.env"

	cfg, err := config.New(configFile, envFile)

	jwt := jwtauth.NewJWTServiceSymmetric(cfg.Auth.JWTServiceName, cfg.Auth.JWTValidServices, cfg.Auth.JWTSecret, 60)

	// Полномочия для TLS соединения
	certMan, err := certmanager.NewCertManager(basePath + "/certs")
	clientCreds, err := certMan.GetClientCredentials()

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx,
		cfg.GRPC.CoinTarget, // Адрес:порт
		//grpc.WithTransportCredentials(insecure.NewCredentials()), // Отключаем TLS
		grpc.WithTransportCredentials(*clientCreds), // Включаем TLS
		grpc.WithUnaryInterceptor(jwt.GetClientInterceptor()),
	)
	if err != nil {
		t.Fatalf("Failed to create gRPC client: %v", err)
	}

	// Coin
	storage, err := pb.NewCoinStorage(conn)
	require.NoError(t, err)

	ctx = context.Background()
	id, err := storage.GetCoinIDByName(ctx, "ALPH")
	require.NoError(t, err)
	require.Equal(t, int64(4), id)

}
