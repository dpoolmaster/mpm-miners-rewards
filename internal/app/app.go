package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/dnsoftware/mpm-miners-processor/pkg/certmanager"
	jwtauth "github.com/dnsoftware/mpm-miners-processor/pkg/jwt"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"

	"github.com/dnsoftware/mpm-shares-processor/pkg/logger"
	otelpkg "github.com/dnsoftware/mpm-shares-processor/pkg/otel"
	"github.com/dnsoftware/mpm-shares-processor/pkg/utils"
	"github.com/dnsoftware/mpmslib/pkg/servicediscovery"

	"github.com/dnsoftware/mpm-miners-rewards/config"

	_ "github.com/golang-migrate/migrate/v4/source/file"

	pb "github.com/dnsoftware/mpm-miners-rewards/internal/adapter/grpc"
	"github.com/dnsoftware/mpm-miners-rewards/internal/adapter/ristretto"
	"github.com/dnsoftware/mpm-miners-rewards/internal/constants"
)

type Dependencies struct {
}

func Run(ctx context.Context, cfg config.Config) (err error) {
	var deps Dependencies
	_ = deps

	basePath, err := utils.GetProjectRoot(constants.ProjectRootAnchorFile)
	if err != nil {
		log.Fatalf("GetProjectRoot failed (app.Run): %s", err.Error())
	}

	etcdConf, err := servicediscovery.NewEtcdConfig(servicediscovery.EtcdConfig{
		Nodes:       strings.Split(cfg.EtcdConfig.Endpoints, ","),
		Username:    cfg.EtcdConfig.Username,
		Password:    cfg.EtcdConfig.Password,
		CertCaPath:  basePath + constants.CaPath,
		CertPath:    basePath + constants.PublicPath,
		CertKeyPath: basePath + constants.PrivatePath,
	})
	if err != nil {
		log.Fatalf("NewEtcdConfig error: %s", err.Error())
	}

	serviceKey := cfg.App.AppID + ":" + constants.ApiBaseUrlGrpc
	serviceAddr := cfg.ApiBaseUrls.Grps
	sd, err := servicediscovery.NewServiceDiscovery(*etcdConf, constants.ServiceDiscoveryPath, serviceKey, serviceAddr, 5, 10)
	if err != nil {
		log.Fatalf("NewServiceDiscovery error: %s", err.Error())
	}

	err = sd.RegisterService(cfg.App.AppID+":"+constants.ApiBaseUrlRest, cfg.ApiBaseUrls.Rest)
	if err != nil {
		log.Fatalf("Rest service register error: %s", err.Error())
	}

	sd.WaitDependencies(cfg.App.Dependencies)
	cfg.App.ServiceDiscoveryList, err = sd.DiscoverAllServices()
	if err != nil {
		log.Fatalf("DiscoverAllServices error: %s", err.Error())
	}
	logger.Log().Info("All services discovered")

	// инициализируем BaseURLs доступа к API внешних сервисов
	cfg.GRPC.CoinTarget = cfg.App.ServiceDiscoveryList[cfg.GRPC.CoinTarget]
	cfg.GRPC.MinerTarget = cfg.App.ServiceDiscoveryList[cfg.GRPC.MinerTarget]

	// Инициализация трассировщика
	otelConfig := otelpkg.Config{
		ServiceName:        cfg.App.Name,
		CollectorEndpoint:  cfg.Otel.Endpoint,
		BatchTimeout:       cfg.Otel.BatchTimeout * time.Second,
		MaxExportBatchSize: cfg.Otel.MaxExportBatchSize,
		MaxQueueSize:       cfg.Otel.MaxQueueSize,
	}
	_ = otelpkg.InitTracer(otelConfig)
	//defer cleanup()
	tracer := otel.Tracer("share-trace")
	_ = tracer

	// Для работы с JWT токенами
	jwt := jwtauth.NewJWTServiceSymmetric(cfg.Auth.JWTServiceName, cfg.Auth.JWTValidServices, cfg.Auth.JWTSecret, 60)

	// Полномочия для TLS соединения
	certMan, err := certmanager.NewCertManager(basePath + "/certs")
	clientCreds, err := certMan.GetClientCredentials()

	// Клиентское GRPC соединение
	conn, err := grpc.DialContext(ctx,
		cfg.GRPC.CoinTarget, // Адрес:порт
		//grpc.WithTransportCredentials(insecure.NewCredentials()), // Отключаем TLS
		grpc.WithTransportCredentials(*clientCreds), // Включаем TLS
		grpc.WithUnaryInterceptor(jwt.GetClientInterceptor()),
	)
	if err != nil {
		logger.Log().Fatal("DialContext error: " + err.Error())
	}

	// Ristretto кэш
	cacheCoin, err := ristretto.NewRistrettoCoinStorage()
	if err != nil {
		logger.Log().Fatal("NewRistrettoCoinStorage error: " + err.Error())
	}
	_ = cacheCoin
	cacheMiner, err := ristretto.NewRistrettoMinerStorage()
	if err != nil {
		logger.Log().Fatal("NewRistrettoMinerStorage error: " + err.Error())
	}
	_ = cacheMiner

	// remote API miners processor
	coinStorage, err := pb.NewCoinStorage(conn)
	if err != nil {
		logger.Log().Fatal("NewCoinStorage error: " + err.Error())
	}
	_ = coinStorage

	minerStorage, err := pb.NewMinerStorage(conn)
	if err != nil {
		logger.Log().Fatal("NewMinerStorage error: " + err.Error())
	}
	_ = minerStorage

	// Настройка graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	log.Println("Shutting down service...")

	return nil
}
