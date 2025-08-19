package aiclient

import (
	"classroom/internal/domain"
	"classroom/pkg/groq"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/google/uuid"
)

type AIExerciseClient struct {
	groqClient *groq.GroqClient
}

func NewAIExerciseClient(groqClient *groq.GroqClient) *AIExerciseClient {
	return &AIExerciseClient{groqClient: groqClient}
}

func (ec *AIExerciseClient) CreateExerciseWithAI(ctx context.Context, payload *domain.CreateExerciseParams) (*domain.ExerciseCollection, error) {
	prompt := domain.Prompt{
		Instructions:   "Create the given number of sentences, each containing exactly one of the target words and their roles listed below. Use the given level vocabulary. Replace the target word in each sentence with a blank (__). Format the output as a JSON array without including any additional formatting symbols or code block delimiters. Make sure to write correct word forms into answer, which will fill the gap.",
		TargetWords:    payload.Words.Words,
		SentenceNumber: payload.Words.WordsCount,
		Level:          string(payload.Level),
		Structure:      domain.Structure{Sentence: "string", Answer: "string"},
	}

	promptString, err := json.Marshal(prompt)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.InternalError)
		return nil, err
	}

	request := groq.ChatRequest{
		Messages: []groq.ChatMessage{
			{
				Role:    "user",
				Content: string(promptString),
			},
		},
		Temperature: 0.7,
		MaxTokens:   2000,
	}

	response, err := ec.groqClient.ChatCompletion(ctx, request)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.InternalError)
		return nil, err
	}

	if len(response.Choices) == 0 {
		err = domain.WrapError(ctx, fmt.Errorf("no response from AI"), domain.InternalError)
		return nil, err
	}

	return convertAIResponseToExerciseCollection(ctx, response.Choices[0].Message.Content)
}

// func (ec *AIExerciseClient) CreateExerciseWithAI(ctx context.Context, payload *domain.CreateExerciseParams) (*domain.ExerciseCollection, error) {
// 	model := ec.geminiClient.GenerativeModel("gemini-1.5-flash")
// 	prompt := domain.Prompt{
// 		Instructions:   "Create the given number of sentences, each containing exactly one of the target words and their roles listed below. Use the given level vocabulary. Replace the target word in each sentence with a blank (__). Format the output as a JSON array without including any additional formatting symbols or code block delimiters. Make sure to write correct word forms into answer, which will fill the gap.",
// 		TargetWords:    payload.Words.Words,
// 		SentenceNumber: payload.Words.WordsCount,
// 		Level:          string(payload.Level),
// 		Structure:      domain.Structure{Sentence: "string", Answer: "string"},
// 	}

// 	promptString, err := json.Marshal(prompt)
// 	if err != nil {
// 		err = domain.WrapError(ctx, err, domain.InternalError)
// 		return nil, err
// 	}

// 	response, err := model.GenerateContent(ctx, genai.Text(promptString))
// 	if err != nil {
// 		err = domain.WrapError(ctx, err, domain.InternalError)
// 		return nil, err
// 	}
// 	return convertAIResponseToExerciseCollection(ctx, getResponse(response))
// }

func shuffleWords(words []string) []string {
	shuffled := make([]string, len(words))
	copy(shuffled, words)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled
}

type AIResponseItem struct {
	Sentence string `json:"sentence"`
	Answer   string `json:"answer"`
}

func convertAIResponseToExerciseCollection(ctx context.Context, aiResponse string) (*domain.ExerciseCollection, error) {
	cleanedAIResponse := strings.TrimPrefix(aiResponse, "```json")
	cleanedAIResponse = strings.TrimSpace(strings.TrimSuffix(cleanedAIResponse, "```"))

	var aiItems []AIResponseItem
	err := json.Unmarshal([]byte(cleanedAIResponse), &aiItems)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.InternalError)
		return nil, err
	}

	exercises := make([]domain.Exercise, 0, len(aiItems))
	words := make([]string, 0, len(aiItems))
	for _, item := range aiItems {
		exercises = append(exercises, domain.Exercise{
			UUID:     uuid.New(),
			Sentence: item.Sentence,
			Answer:   item.Answer,
		})
		words = append(words, item.Answer)
	}
	return &domain.ExerciseCollection{Exercises: exercises, Words: shuffleWords(words)}, nil
}
