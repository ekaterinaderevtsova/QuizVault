package service

import (
	aiclient "classroom/internal/infrastructure/ai_client"
	grpcclient "classroom/internal/infrastructure/grpc_client"
	"classroom/internal/infrastructure/repository"
	"errors"
)

var ErrUserNoRights = errors.New("user does not have rights to perform this action in the classroom")

type Service struct {
	ClassroomParticipantService *ClassroomParticipantService
	ClassroomInvitationService  *ClassroomInvitationService
	ClassroomService            *ClassroomService
	ExerciseService             *ExerciseService
	ModuleService               *ModuleService
	WordService                 *WordService
}

func NewService(gRPCClient *grpcclient.GRPCClient, repository *repository.Repository, aiClient *aiclient.AIClient) *Service {
	return &Service{
		ClassroomParticipantService: NewClassroomParticipantService(
			gRPCClient.UserServiceClient,
			repository.ClassroomParticipantRepository,
			repository.ClassroomInvitationRepository,
			repository.TransactionRepository,
		),
		ClassroomInvitationService: NewClassroomInvitationService(
			repository.ClassroomInvitationRepository,
			repository.ClassroomParticipantRepository,
			repository.TransactionRepository,
			gRPCClient.UserServiceClient,
			gRPCClient.TelegramBotServiceClient,
		),
		ExerciseService: NewExerciseService(
			repository.WordRepository,
			aiClient.ExerciseAIClient,
			repository.ClassroomRepository,
			repository.ClassroomParticipantRepository,
		),
		ModuleService: NewModuleService(
			repository.ModuleRepository,
			repository.ClassroomParticipantRepository,
			repository.ClassroomRepository,
			repository.TransactionRepository,
		),
		WordService: NewWordService(
			repository.WordRepository,
			aiClient.WordAIClient,
			repository.ClassroomRepository,
			repository.ClassroomParticipantRepository,
			repository.TransactionRepository,
		),
		ClassroomService: NewClassroomService(
			repository.ClassroomRepository,
			repository.ClassroomParticipantRepository,
			repository.TransactionRepository,
		),
	}
}
