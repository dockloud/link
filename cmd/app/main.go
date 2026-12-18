package main

import (
	"log"
	"net"

	pb "github.com/dockloud/contract/gen/link/v1"
	cache "github.com/dockloud/link/internal/infrastructure/cache/redis"
	"github.com/dockloud/link/internal/infrastructure/config"
	database "github.com/dockloud/link/internal/infrastructure/database/postgres"
	"github.com/dockloud/link/internal/infrastructure/document"
	"github.com/dockloud/link/internal/infrastructure/link"
	"github.com/dockloud/link/internal/transport/grpc/auth"
	"github.com/dockloud/link/internal/transport/grpc/client"
	"github.com/dockloud/link/internal/transport/grpc/server"
	usecase "github.com/dockloud/link/internal/usecase/link"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	conf, err := config.LoadMergedConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	docConf, ok := conf.Dependencies["dockloud-document"]
	if !ok {
		log.Fatalf("failed to load dependencies")
	}

	docClient, err := client.NewDocumentClient(
		docConf.Address,
		conf.ID,
		conf.Name,
		conf.JWT.ServiceSecret,
	)
	if err != nil {
		log.Fatalf("failed to create document client: %v", err)
	}

	db, err := database.NewPostgresDB(conf.Database.URL)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	cch, err := cache.NewRedisCache(conf.Redis.URL)
	if err != nil {
		log.Fatalf("failed to connect to cache: %v", err)
	}

	linkRepo := link.NewRepository(db, cch)
	docRepo := document.NewRepository(*docClient)
	linkService := usecase.NewService(linkRepo, docRepo)

	lis, err := net.Listen("tcp", conf.Port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	gwayConf, ok := conf.Dependencies["dockloud-gateway"]
	if !ok {
		log.Fatalf("failed to load dependencies")
	}

	keyring := auth.Keyring{
		gwayConf.ID: {
			ID:      gwayConf.ID,
			Service: gwayConf.Name,
			Secret:  conf.JWT.GatewaySecret,
		},
	}
	authInterceptor, err := auth.NewKeyringInterceptor(keyring)
	if err != nil {
		log.Fatalf("failed to create interceptor: %v", err)
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(authInterceptor))
	healthServer := health.NewServer()

	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	pb.RegisterLinkServiceServer(grpcServer, server.NewLinkServer(*linkService))
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
