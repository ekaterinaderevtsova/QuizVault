package main

import (
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"user/internal/config"
	"user/internal/infrastructure/repository"
	"user/internal/service"
	"user/pkg/database"

	grpcHandler "user/internal/transport/grpc/handler"
	httpHandler "user/internal/transport/http/handler"
)

func main() {
	newConfig, err := config.NewConfig()
	if err != nil {
		slog.Error("Failed to create config", "err", err)
		os.Exit(1)
	}

	err = database.RunMigrations(newConfig.DBSource)
	if err != nil {
		slog.Error("Failed to execute migrations", "err", err)
		os.Exit(1)
	}

	newPool, err := database.NewPGXPool(newConfig.DBSource)
	if err != nil {
		slog.Error("Failed to create connection pool", "err", err)
		os.Exit(1)
	}
	defer newPool.Close()

	newRepository := repository.NewRepository(newPool)
	newService := service.NewService(newRepository, newConfig)
	newHTTPHandler := httpHandler.NewHTTPHandler(newService, newConfig)

	newGRPCHandler := grpcHandler.NewGRPCHandler(newService)
	grpcServ := newGRPCHandler.SetRoutes()

	userGRPCAddress := fmt.Sprintf(":%s", newConfig.GRPCServerPort)
	lis, err := net.Listen("tcp", userGRPCAddress)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer lis.Close()

	httpServ := newHTTPHandler.InitRouter(newConfig)
	go func() {
		if err := httpServ.Listen(":" + newConfig.HTTPServerPort); err != nil {
			slog.Error("Failed to create connection pool", "err", err)
			os.Exit(1)
		}
	}()

	go func() {
		log.Printf("gRPC server is listening on %s", userGRPCAddress)
		if err := grpcServ.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop

	slog.Info("Shutting down gracefully...")

	if err := httpServ.Shutdown(); err != nil {
		slog.Error("Error during shutdown", "err", err)
		os.Exit(1)
	}

	slog.Info("Server has shut down")
}
