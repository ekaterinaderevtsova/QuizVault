package aiclient

import (
	"classroom/pkg/groq"
)

type AIClient struct {
	WordAIClient     *AIWordClient
	ExerciseAIClient *AIExerciseClient
}

func NewAIClient(groqClient *groq.GroqClient) *AIClient {
	return &AIClient{
		WordAIClient:     NewAIWordClient(groqClient),
		ExerciseAIClient: NewAIExerciseClient(groqClient),
	}
}
