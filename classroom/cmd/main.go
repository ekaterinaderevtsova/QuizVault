package main

import (
	"classroom/internal/config"
	aiclient "classroom/internal/infrastructure/ai_client"
	grpcclient "classroom/internal/infrastructure/grpc_client"
	"classroom/internal/infrastructure/repository"
	"classroom/internal/service"
	"classroom/internal/transport/grpc/handler"
	httpHandler "classroom/internal/transport/http/handler"
	"classroom/internal/transport/http/middleware"
	"classroom/pkg/database"
	"classroom/pkg/groq"
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	classroomPB "classroom/pkg/api/classroom/gen"
	telegramBotPB "classroom/pkg/api/telegrambot/gen"
	userPB "classroom/pkg/api/user/gen"
)

func main() {
	// logger.InitLogger()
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

	groqClient := groq.NewGroqClient(newConfig.GroqAPIKey)

	userServiceAddress := fmt.Sprintf("%s:%s", newConfig.UserServiceHost, newConfig.UserServicePort)
	userConn, err := grpc.NewClient(userServiceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		// TODO: refactor log
		log.Fatalf("failed to listen: %v", err)
	}
	defer userConn.Close()

	telegramBotServiceAddress := fmt.Sprintf("%s:%s", newConfig.TelegramBotServiceHost, newConfig.TelegramBotServicePort)
	telegramBotConn, err := grpc.NewClient(telegramBotServiceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		// TODO: refactor log
		log.Fatalf("failed to listen: %v", err)
	}
	defer telegramBotConn.Close()

	userServiceClient := userPB.NewUserServiceClient(userConn)
	telegramBotServiceClient := telegramBotPB.NewTelegramBotServiceClient(telegramBotConn)

	gRPCClient := grpcclient.NewGRPCClient(telegramBotServiceClient, userServiceClient)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	newRepository := repository.NewRepository(newPool)
	newAIClient := aiclient.NewAIClient(groqClient)
	newService := service.NewService(gRPCClient, newRepository, newAIClient)
	newHTTPHandler := httpHandler.NewHTTPHandler(newService)

	// Создаем gRPC сервер
	grpcServer := grpc.NewServer()

	// Создаем handler напрямую
	classroomHandler := handler.NewClassroomInvitationHandler(newService.ClassroomInvitationService)

	// Регистрируем сервис напрямую
	classroomPB.RegisterClassroomServiceServer(grpcServer, classroomHandler)

	// Включаем reflection для отладки
	reflection.Register(grpcServer)

	// Настраиваем listener
	classroomGRPCAddress := fmt.Sprintf(":%s", newConfig.GRPCServerPort)
	lis, err := net.Listen("tcp", classroomGRPCAddress)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer lis.Close()

	// Запускаем gRPC сервер
	log.Printf("ClassroomService registered successfully")

	go func() {
		log.Printf("gRPC server is listening on %s", classroomGRPCAddress)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	// newGRPCHandler := gRPCHandler.NewGRPCHandler(newService)
	// grpcServ := newGRPCHandler.SetRoutes()

	// classroomGRPCAddress := fmt.Sprintf("%s:%s", newConfig.GRPCServerHost, newConfig.GRPCServerPort)
	// lis, err := net.Listen("tcp", classroomGRPCAddress)
	// if err != nil {
	// 	log.Fatalf("failed to listen: %v", err)
	// }
	// defer lis.Close()

	// go func() {
	// 	log.Printf("gRPC server is listening on %s", classroomGRPCAddress)
	// 	if err := grpcServ.Serve(lis); err != nil {
	// 		log.Fatalf("failed to serve gRPC: %v", err)
	// 	}
	// }()

	httpErrCh := make(chan error, 1)

	go func() {
		if err := startHTTPServer(ctx, newConfig, newHTTPHandler); err != nil {
			httpErrCh <- err
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigChan:
		slog.Error("Received signal", "sig", sig)
	case err := <-httpErrCh:
		slog.Error("HTTP server error", "err", err)
	}

	cancel()
	slog.Info("Shutting down services...")

	time.Sleep(3 * time.Second)

	slog.Info("Application exited gracefully")
}

func startHTTPServer(ctx context.Context, cfg *config.Config, handler *httpHandler.HTTPHandler) error {
	app := fiber.New()
	app.Use(fiberLogger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	app.Options("/*", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	app.Use(jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(cfg.JWTAccessSecret)},
	}))

	app.Get("/classroom/health", func(c *fiber.Ctx) error {
		return c.SendStatus(204)
	})

	app.Use(middleware.ExtractParamsFromToken)

	handler.SetWordRoutes(app)

	serverShutdown := make(chan struct{})
	go func() {
		<-ctx.Done()
		slog.Warn("Context done, shutting down server")
		if err := app.Shutdown(); err != nil {
			slog.Error("Error during server shutdown", "err", err)
		}
		close(serverShutdown)
	}()

	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		slog.Error("Failed to start HTTP server", "err", err)
		return fmt.Errorf("failed to start HTTP server: %v", err)
	}
	slog.Info("Server is listening on port", "port", cfg.ServerPort)

	<-serverShutdown
	slog.Info("Server has shut down")
	return nil
}
