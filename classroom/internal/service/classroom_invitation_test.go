package service

// import (
// 	"classroom/internal/converter"
// 	"classroom/internal/domain"
// 	"classroom/mocks"
// 	"context"
// 	"testing"

// 	"github.com/google/uuid"
// 	"github.com/stretchr/testify/assert"
// )

// func TestCreateClassroomInvitation(t *testing.T) {
// 	userRepoMock := new(mocks.IUserRepository)
// 	classroomInvitationRepoMock := new(mocks.IClassroomInvitationRepository)
// 	classroomInvitationProdMock := new(mocks.IClassroomInvitationProducer)
// 	classroomParticipantRepoMock := new(mocks.IClassroomParticipantRepository)

// 	classroomInvitationService := NewClassroomInvitationService(userRepoMock, classroomInvitationProdMock, classroomInvitationRepoMock, classroomParticipantRepoMock)
// 	ctx := context.Background()

// 	type TestCase struct {
// 		description         string
// 		inputInvitationInfo *domain.CreateClassroomInvitationPayload
// 		userAccessType      domain.AccessType
// 		receiverUUID        uuid.UUID
// 		classroomInvitation *domain.CreatedClassroomInvitation
// 		outputInvitee       *domain.Invitee
// 		expectedError       error
// 	}

// 	tests := []TestCase{
// 		{
// 			description: "Should successfully send classroom invitation",
// 			inputInvitationInfo: &domain.CreateClassroomInvitationPayload{
// 				ClassroomUUID: uuid.MustParse("44a66070-4fa5-459c-b8de-ac9784a8673f"),
// 				SenderUUID:    uuid.MustParse("32e02f66-563b-4c67-b2bf-52bd79c1401c"),
// 				ReceiverName:  "Receiver",
// 				AccessType:    domain.Editor,
// 			},
// 			userAccessType: domain.Owner,
// 			receiverUUID:   uuid.MustParse("a2be4f17-f862-47f6-af44-73a1f6529403"),
// 			classroomInvitation: &domain.CreatedClassroomInvitation{
// 				InvitationUUID: uuid.MustParse("a22f9508-1c6b-4714-bca7-346f204a0ac4"),
// 				SenderUUID:     uuid.MustParse("32e02f66-563b-4c67-b2bf-52bd79c1401c"),
// 				ReceiverUUID:   uuid.MustParse("a2be4f17-f862-47f6-af44-73a1f6529403"),
// 				ClassroomName:  "Classroom",
// 			},
// 			outputInvitee: &domain.Invitee{
// 				UUID:           uuid.MustParse("a2be4f17-f862-47f6-af44-73a1f6529403"),
// 				Name:           "Receiver",
// 				AccessType:     domain.Editor,
// 				InvitationUUID: uuid.MustParse("a22f9508-1c6b-4714-bca7-346f204a0ac4"),
// 			},
// 			expectedError: nil,
// 		},
// 		{
// 			description: "Should fail send classroom invitation as the sender is not an owner",
// 			inputInvitationInfo: &domain.CreateClassroomInvitationPayload{
// 				ClassroomUUID: uuid.MustParse("43e0ac6b-cee7-4780-99bc-d1babc115c55"),
// 				SenderUUID:    uuid.MustParse("41bb40ae-d5cd-4d27-880f-067f851a29e6"),
// 				ReceiverName:  "Receiver",
// 				AccessType:    domain.Editor,
// 			},
// 			userAccessType:      domain.Editor,
// 			receiverUUID:        uuid.Nil,
// 			classroomInvitation: nil,
// 			outputInvitee:       nil,
// 			expectedError:       domain.WrapError(ErrUserNoRights, domain.Forbidden, context.Background()),
// 		},
// 		{
// 			description: "Should fail send classroom invitation as the sender is not an owner",
// 			inputInvitationInfo: &domain.CreateClassroomInvitationPayload{
// 				ClassroomUUID: uuid.MustParse("43e0ac6b-cee7-4780-99bc-d1babc115c55"),
// 				SenderUUID:    uuid.MustParse("083a9802-1bbf-4cd8-b4e7-3a1436ae61b4"),
// 				ReceiverName:  "Receiver",
// 				AccessType:    domain.Viewer,
// 			},
// 			userAccessType:      domain.Editor,
// 			receiverUUID:        uuid.Nil,
// 			classroomInvitation: nil,
// 			outputInvitee:       nil,
// 			expectedError:       domain.WrapError(ErrUserNoRights, domain.Forbidden, context.Background()),
// 		},
// 	}

// 	for _, test := range tests {
// 		t.Run(test.description, func(t *testing.T) {
// 			classroomParticipantRepoMock.On("GetParticipantAccessType", ctx, test.inputInvitationInfo.ClassroomUUID, test.inputInvitationInfo.SenderUUID).Return(test.userAccessType, nil)
// 			userRepoMock.On("GetUserUUIDByName", ctx, test.inputInvitationInfo.ReceiverName).Return(test.receiverUUID, nil)
// 			classroomInvitationRepoMock.On("CreateClassroomInvitation", ctx, converter.ToClassroomInvitation(test.inputInvitationInfo.ClassroomUUID, test.inputInvitationInfo.SenderUUID, test.receiverUUID, test.inputInvitationInfo.AccessType)).
// 				Return(test.classroomInvitation, nil)
// 			classroomInvitationProdMock.On("SendCreatedClassroomInvitationEvent", test.classroomInvitation).Return(nil)

// 			invitee, err := classroomInvitationService.CreateClassroomInvitation(ctx, test.inputInvitationInfo)

// 			if test.expectedError == nil {
// 				assert.NoError(t, err)
// 				assert.Equal(t, invitee, test.outputInvitee)
// 			} else {
// 				assert.Error(t, err)
// 				assert.Equal(t, test.expectedError, err)
// 				assert.Nil(t, invitee)
// 			}
// 		})
// 	}
// }
