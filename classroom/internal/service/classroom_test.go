package service

// import (
// 	"classroom/internal/domain"
// 	"classroom/mocks"
// 	"context"
// 	"testing"

// 	"github.com/google/uuid"
// 	"github.com/stretchr/testify/assert"
// )

// func TestUpdateClassroom(t *testing.T) {
// 	classroomRepoMock := new(mocks.IClassroomRepository)
// 	classroomParticipantRepoMock := new(mocks.IClassroomParticipantRepository)

// 	classroomService := NewClassroomService(classroomRepoMock, classroomParticipantRepoMock)
// 	ctx := context.Background()

// 	type TestCase struct {
// 		description    string
// 		inputPayload   *domain.UpdateClassroomPayload
// 		userAccessType domain.AccessType
// 		output         *domain.ClassroomForUser
// 		expectedError  error
// 	}

// 	newName := "newName"
// 	newLevel := domain.B1

// 	tests := []TestCase{
// 		{
// 			description:    "Should successfully update classroom (attempt from the owner)",
// 			userAccessType: domain.Owner,
// 			inputPayload: &domain.UpdateClassroomPayload{
// 				ClassroomUUID: uuid.MustParse("bda947c1-224b-44de-801a-3bd6c3e50e0d"),
// 				UserUUID:      uuid.MustParse("5115dfe8-eb89-45f8-aae5-0c8a87b58aa9"),
// 				Name:          &newName,
// 				Level:         &newLevel,
// 			},
// 			output: &domain.ClassroomForUser{
// 				UUID:             uuid.MustParse("bda947c1-224b-44de-801a-3bd6c3e50e0d"),
// 				Name:             "newName",
// 				Level:            "B1",
// 				UserAccessType:   "owner",
// 				ParticipantCount: 1,
// 				ModuleCount:      0,
// 			},
// 			expectedError: nil,
// 		},
// 		{
// 			description:    "Should fail update classroom as the user is not an owner)",
// 			userAccessType: domain.Editor,
// 			inputPayload: &domain.UpdateClassroomPayload{
// 				ClassroomUUID: uuid.MustParse("4ecfedd1-3130-4b3b-9c74-6bb1f3a0926c"),
// 				UserUUID:      uuid.MustParse("62fc0dd3-df76-4a03-bb77-aa50a11eb3da"),
// 				Name:          &newName,
// 				Level:         &newLevel,
// 			},
// 			output:        nil,
// 			expectedError: domain.WrapError(ErrUserNoRights, domain.Forbidden, context.Background()),
// 		},
// 		{
// 			description:    "Should fail update classroom as the user is not an owner)",
// 			userAccessType: domain.Viewer,
// 			inputPayload: &domain.UpdateClassroomPayload{
// 				ClassroomUUID: uuid.MustParse("737afc7c-5351-46d1-9a61-b914bdaacd66"),
// 				UserUUID:      uuid.MustParse("c0011f33-c7f1-42d9-bad4-721f4aba05c7"),
// 				Name:          &newName,
// 				Level:         &newLevel,
// 			},
// 			output:        nil,
// 			expectedError: domain.WrapError(ErrUserNoRights, domain.Forbidden, context.Background()),
// 		},
// 	}

// 	for _, test := range tests {
// 		t.Run(test.description, func(t *testing.T) {
// 			classroomParticipantRepoMock.On("GetParticipantAccessType", ctx, test.inputPayload.ClassroomUUID, test.inputPayload.UserUUID).Return(test.userAccessType, nil)
// 			classroomRepoMock.On("UpdateClassroom", ctx, test.inputPayload).Return(test.output, nil)

// 			updatedClassroom, err := classroomService.UpdateClassroom(context.Background(), test.inputPayload)

// 			if test.expectedError == nil {
// 				assert.NoError(t, err)
// 				assert.Equal(t, updatedClassroom, test.output)
// 			} else {
// 				assert.Error(t, err)
// 				assert.Equal(t, test.expectedError, err)
// 				assert.Nil(t, updatedClassroom)
// 			}
// 		})
// 	}
// }

// func TestDeleteClassroom(t *testing.T) {
// 	classroomRepoMock := new(mocks.IClassroomRepository)
// 	classroomParticipantRepoMock := new(mocks.IClassroomParticipantRepository)

// 	classroomService := NewClassroomService(classroomRepoMock, classroomParticipantRepoMock)
// 	ctx := context.Background()

// 	type TestCase struct {
// 		description        string
// 		inputClassroomUUID uuid.UUID
// 		inputUserUUID      uuid.UUID
// 		userAccessType     domain.AccessType
// 		expectedError      error
// 	}

// 	tests := []TestCase{
// 		{
// 			description:        "Should successfully delete classroom (attempt from the owner)",
// 			inputClassroomUUID: uuid.MustParse("bda947c1-224b-44de-801a-3bd6c3e50e0d"),
// 			inputUserUUID:      uuid.MustParse("5115dfe8-eb89-45f8-aae5-0c8a87b58aa9"),
// 			userAccessType:     domain.Owner,
// 			expectedError:      nil,
// 		},
// 		{
// 			description:        "Should fail delete classroom as the user is not an owner)",
// 			inputClassroomUUID: uuid.MustParse("4ecfedd1-3130-4b3b-9c74-6bb1f3a0926c"),
// 			inputUserUUID:      uuid.MustParse("62fc0dd3-df76-4a03-bb77-aa50a11eb3da"),
// 			userAccessType:     domain.Editor,
// 			expectedError:      domain.WrapError(ErrUserNoRights, domain.Forbidden, context.Background()),
// 		},
// 		{
// 			description:        "Should fail delete classroom as the user is not an owner)",
// 			inputClassroomUUID: uuid.MustParse("737afc7c-5351-46d1-9a61-b914bdaacd66"),
// 			inputUserUUID:      uuid.MustParse("c0011f33-c7f1-42d9-bad4-721f4aba05c7"),
// 			userAccessType:     domain.Viewer,
// 			expectedError:      domain.WrapError(ErrUserNoRights, domain.Forbidden, context.Background()),
// 		},
// 	}

// 	for _, test := range tests {
// 		t.Run(test.description, func(t *testing.T) {
// 			classroomParticipantRepoMock.On("GetParticipantAccessType", ctx, test.inputClassroomUUID, test.inputUserUUID).Return(test.userAccessType, nil)
// 			classroomRepoMock.On("DeleteClassroom", ctx, test.inputClassroomUUID).Return(nil)

// 			err := classroomService.DeleteClassroom(context.Background(), test.inputClassroomUUID, test.inputUserUUID)

// 			if test.expectedError == nil {
// 				assert.NoError(t, err)
// 			} else {
// 				assert.Error(t, err)
// 				assert.Equal(t, test.expectedError, err)
// 			}
// 		})
// 	}
// }
