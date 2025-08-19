package handler

import (
	pb "user/pkg/api/user/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func (h *GRPCHandler) SetRoutes() *grpc.Server {
	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, h.userHandler)
	reflection.Register(s)
	return s
}
