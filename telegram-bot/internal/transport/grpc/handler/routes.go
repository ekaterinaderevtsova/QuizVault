package handler

import (
	pb "telegram-bot/pkg/api/telegrambot/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func (h *GRPCHandler) SetRoutes() *grpc.Server {
	s := grpc.NewServer()
	pb.RegisterTelegramBotServiceServer(s, h.telegramBotHandler)
	reflection.Register(s)
	return s
}
