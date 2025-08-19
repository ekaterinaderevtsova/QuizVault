package main

import (
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"telegram-bot/internal/config"
	grpcclient "telegram-bot/internal/infrastructure/grpc_client"
	publisher "telegram-bot/internal/infrastructure/publisher"
	"telegram-bot/internal/service"
	"time"

	grpcHandler "telegram-bot/internal/transport/grpc/handler"

	telegramHandler "telegram-bot/internal/transport/telegram/handler"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gopkg.in/telebot.v4"

	classroomPB "telegram-bot/pkg/api/classroom/gen"
	userPB "telegram-bot/pkg/api/user/gen"
)

func main() {
	// logger.InitLogger()
	newConfig, err := config.NewConfig()
	if err != nil {
		slog.Error("Failed to create config", "error", err)
		os.Exit(1)
	}

	bot, err := telebot.NewBot(telebot.Settings{
		Token: newConfig.TelegramBotToken,
	})
	if err != nil {
		slog.Error("Failed to start Telegram bot", "error", err)
		os.Exit(1)
	}

	userServiceAddress := fmt.Sprintf("%s:%s", newConfig.UserServiceHost, newConfig.UserServicePort)
	userConn, err := grpc.NewClient(userServiceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		// TODO: refactor log
		log.Fatalf("failed to listen: %v", err)
	}
	defer userConn.Close()

	userServiceClient := userPB.NewUserServiceClient(userConn)

	classroomServiceAddress := fmt.Sprintf("%s:%s", newConfig.ClassroomServiceHost, newConfig.ClassroomServicePort)
	classroomConn, err := grpc.NewClient(classroomServiceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		// TODO: refactor log
		log.Fatalf("failed to listen: %v", err)
	}
	defer classroomConn.Close()

	classroomServiceClient := classroomPB.NewClassroomServiceClient(classroomConn)

	newGRPCClient := grpcclient.NewGRPCClient(classroomServiceClient, userServiceClient)

	newPublisher := publisher.NewTelegramPublisher(bot)
	newService := service.NewService(newPublisher, newGRPCClient)
	newTelegramHandler := telegramHandler.NewTelegramHandler(bot, newService, newConfig)

	newGRPCHandler := grpcHandler.NewGRPCHandler(newService)
	grpcServ := newGRPCHandler.SetRoutes()

	userGRPCAddress := fmt.Sprintf("%s:%s", newConfig.GRPCServerHost, newConfig.GRPCServerPort)
	lis, err := net.Listen("tcp", userGRPCAddress)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	telegramErrCh := make(chan error, 1)

	// TODO: move to telegram handler package
	go func() {
		newTelegramHandler.SetCommands(bot)
		newTelegramHandler.SetHandlers(bot)
		bot.Start()
		telegramErrCh <- nil
	}()

	go func() {
		log.Printf("gRPC server is listening on %s", userGRPCAddress)
		if err := grpcServ.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigChan:
		slog.Error("Received signal", "sig", sig)
	case err := <-telegramErrCh:
		slog.Error("Telegram bot error", "err", err)
	}

	slog.Info("Shutting down services...")
	bot.Stop()
	slog.Info("Telegram bot stopped")

	time.Sleep(3 * time.Second)

	slog.Info("Application exited gracefully")
}
