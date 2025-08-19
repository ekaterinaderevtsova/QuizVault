package handler

import (
	"context"

	"user/internal/domain"
	pb "user/pkg/api/user/gen"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"
)

type IUserService interface {
	CreateUser(ctx context.Context, telegramID int64, name string) error
	GetUserByUUID(ctx context.Context, uuid uuid.UUID) (*domain.User, error)
	GetUserByName(ctx context.Context, name string) (*domain.User, error)
}

type UserHandler struct {
	pb.UnimplementedUserServiceServer
	userService IUserService
}

func NewUserHandler(userService IUserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (s *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*emptypb.Empty, error) {
	err := s.userService.CreateUser(ctx, req.TelegramId, req.Name)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *UserHandler) GetUserByUUID(ctx context.Context, req *pb.GetUserByUUIDRequest) (*pb.GetUserResponse, error) {
	uuid, err := uuid.Parse(req.Uuid)
	if err != nil {
		return nil, err
	}

	user, err := s.userService.GetUserByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	// TODO: Create converter
	return &pb.GetUserResponse{
		Uuid:       user.UUID.String(),
		Name:       user.Name,
		TelegramId: user.TelegramID,
	}, nil
}

func (s *UserHandler) GetUserByName(ctx context.Context, req *pb.GetUserByNameRequest) (*pb.GetUserResponse, error) {
	user, err := s.userService.GetUserByName(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	// TODO: Create converter
	return &pb.GetUserResponse{
		Uuid:       user.UUID.String(),
		Name:       user.Name,
		TelegramId: user.TelegramID,
	}, nil
}
