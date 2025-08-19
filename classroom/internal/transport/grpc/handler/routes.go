package handler

import (
	pb "classroom/pkg/api/classroom/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func (h *GRPCHandler) SetRoutes() *grpc.Server {
	s := grpc.NewServer()
	pb.RegisterClassroomServiceServer(s, h.ClassroomInvitationHandler)
	reflection.Register(s)
	return s
}
