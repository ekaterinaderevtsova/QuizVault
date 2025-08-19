package tests

import (
	"classroom/internal/domain"
	"classroom/internal/service"
	"classroom/mocks"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateExercise(t *testing.T) {
	ctx := context.Background()
	errDatabase := errors.New("database error")

	type TestCase struct {
		description string
		input       *domain.CreateExercisePayload
		mockSetup   func(
			cpRepo *mocks.IClassroomParticipantRepository,
			cRepo *mocks.IClassroomRepository,
			wRepo *mocks.IWordRepository,
			eClient *mocks.IExerciseClient,
		)
		expectedOutput *domain.ExerciseCollection
		expectedErr    error
	}

	tests := []TestCase{
		{
			description: "User is participant and exercise creation is successful",
			input: &domain.CreateExercisePayload{
				UserUUID:      uuid.MustParse("f518b095-ae8f-4319-a89d-1fce24672dfc"),
				ModuleUUID:    uuid.MustParse("ef809e69-b685-4e62-a57f-33270770d285"),
				ClassroomUUID: uuid.MustParse("163cb8bb-bab6-418f-a636-aacfd76647eb"),
			},
			mockSetup: func(cpRepo *mocks.IClassroomParticipantRepository, cRepo *mocks.IClassroomRepository, wRepo *mocks.IWordRepository, eClient *mocks.IExerciseClient) {
				cpRepo.
					On("GetIsParticipantInClassroom", ctx, mock.Anything, mock.Anything).
					Return(true, nil)

				cRepo.
					On("GetClassroomLevel", ctx, mock.Anything).
					Return(domain.Level("A2"), nil)

				wRepo.
					On("GetWordsForExercise", ctx, mock.Anything).
					Return(&domain.WordsForExercise{
						Words: []domain.WordForExercise{
							{Word: "run", Type: "verb"},
							{Word: "beautiful", Type: "adjective"},
							{Word: "quickly", Type: "adverb"},
						},
						WordsCount: 3,
					}, nil)

				eClient.
					On("CreateExerciseWithAI", ctx, mock.Anything).
					Return(&domain.ExerciseCollection{
						Exercises: []domain.Exercise{
							{UUID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Sentence: "Every morning, I _____ in the park.", Answer: "run"},
							{UUID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), Sentence: "The flowers in spring are very _____.", Answer: "beautiful"},
							{UUID: uuid.MustParse("33333333-3333-3333-3333-333333333333"), Sentence: "She completed the task very _____.", Answer: "quickly"},
						},
						Words: []string{"run", "beautiful", "quickly"},
					}, nil)
			},
			expectedOutput: &domain.ExerciseCollection{
				Exercises: []domain.Exercise{
					{UUID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Sentence: "Every morning, I _____ in the park.", Answer: "run"},
					{UUID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), Sentence: "The flowers in spring are very _____.", Answer: "beautiful"},
					{UUID: uuid.MustParse("33333333-3333-3333-3333-333333333333"), Sentence: "She completed the task very _____.", Answer: "quickly"},
				},
				Words: []string{"run", "beautiful", "quickly"},
			},
			expectedErr: nil,
		},
		{
			description: "GetClassroomLevel returns error",
			input: &domain.CreateExercisePayload{
				UserUUID:      uuid.MustParse("f518b095-ae8f-4319-a89d-1fce24672dfc"),
				ModuleUUID:    uuid.MustParse("ef809e69-b685-4e62-a57f-33270770d285"),
				ClassroomUUID: uuid.MustParse("163cb8bb-bab6-418f-a636-aacfd76647eb"),
			},
			mockSetup: func(cpRepo *mocks.IClassroomParticipantRepository, cRepo *mocks.IClassroomRepository, wRepo *mocks.IWordRepository, eClient *mocks.IExerciseClient) {
				cpRepo.
					On("GetIsParticipantInClassroom", ctx, mock.Anything, mock.Anything).
					Return(true, nil)

				cRepo.
					On("GetClassroomLevel", ctx, mock.Anything).
					Return(domain.A1, errDatabase)

				wRepo.
					On("GetWordsForExercise", ctx, mock.Anything).
					Return(nil, nil).Maybe()

				eClient.
					On("CreateExerciseWithAI", ctx, mock.Anything).
					Return(nil, nil).Maybe()
			},
			expectedOutput: nil,
			expectedErr:    errDatabase,
		},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {
			// Recreate mocks before each test
			exerciseClientMock := new(mocks.IExerciseClient)
			wordRepositoryMock := new(mocks.IWordRepository)
			classroomParticipantRepositoryMock := new(mocks.IClassroomParticipantRepository)
			classroomRepositoryMock := new(mocks.IClassroomRepository)

			exerciseService := service.NewExerciseService(
				wordRepositoryMock,
				exerciseClientMock,
				classroomRepositoryMock,
				classroomParticipantRepositoryMock,
			)

			test.mockSetup(classroomParticipantRepositoryMock, classroomRepositoryMock, wordRepositoryMock, exerciseClientMock)

			exercises, err := exerciseService.CreateExercise(ctx, test.input)

			if test.expectedErr != nil {
				assert.Error(t, err)
				assert.Nil(t, exercises)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.expectedOutput, exercises)
			}
		})
	}
}
