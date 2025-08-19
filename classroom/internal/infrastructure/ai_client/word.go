package aiclient

import (
	"classroom/internal/domain"
	"classroom/pkg/groq"
	"context"
	"fmt"
	"strings"
)

type AIWordClient struct {
	groqClient *groq.GroqClient
}

func NewAIWordClient(groqClient *groq.GroqClient) *AIWordClient {
	return &AIWordClient{groqClient: groqClient}
}

func (wc *AIWordClient) GenerateDefinition(ctx context.Context, payload *domain.GenerateWordDetailsPayload, level domain.Level) (*domain.GenerateDefinition, error) {
	prompt := fmt.Sprintf(`Provide ONLY a one-sentence definition of the word '%s' as a '%s' for %s-level learners.
		Requirements:
		- Do not use the word '%s' in the definition
		- Keep it simple and clear
		- Return only the definition, no additional text or explanations`, payload.Word, payload.Type, level, payload.Word) // prompt := fmt.Sprintf("Provide a one-sentence definition of the word '%s' as a '%s' suitable for a %s-level learner. Avoid using the word itself in the definition. Make the explanation clear and simple.", payload.Word, payload.Type, level)

	request := groq.ChatRequest{
		Messages: []groq.ChatMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.1, // Еще ниже для более предсказуемого формата
		MaxTokens:   100, // Меньше токенов = меньше "болтовни"
	}

	resp, err := wc.groqClient.ChatCompletion(ctx, request)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.InternalError)
		return nil, err
	}

	if len(resp.Choices) == 0 {
		err = domain.WrapError(ctx, fmt.Errorf("no response from AI"), domain.InternalError)
		return nil, err
	}

	return &domain.GenerateDefinition{
		Definition: strings.TrimSpace(resp.Choices[0].Message.Content),
	}, nil
}

func (wc *AIWordClient) GenerateExample(ctx context.Context, payload *domain.GenerateWordDetailsPayload, level domain.Level) (*domain.GenerateExample, error) {
	prompt := fmt.Sprintf(`Provide ONLY one simple example sentence using the word '%s' as a '%s' for %s-level learners.
		Requirements:
		- Use simple vocabulary and grammar
		- Show the word in clear context
		- Return only the example sentence, no additional text or explanations`, payload.Word, payload.Type, level)
	// prompt := fmt.Sprintf("Create an example sentence using the word '%s' as a '%s' that is suitable for a %s-level learner. Ensure the sentence is clear, contextually relevant, and demonstrates the meaning of the word effectively.", payload.Word, payload.Type, level)

	request := groq.ChatRequest{
		Messages: []groq.ChatMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.5, // Средняя температура для разнообразных примеров
		MaxTokens:   300,
	}

	resp, err := wc.groqClient.ChatCompletion(ctx, request)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.InternalError)
		return nil, err
	}

	if len(resp.Choices) == 0 {
		err = domain.WrapError(ctx, fmt.Errorf("no response from AI"), domain.InternalError)
		return nil, err
	}

	return &domain.GenerateExample{
		Example: strings.TrimSpace(resp.Choices[0].Message.Content),
	}, nil
}
