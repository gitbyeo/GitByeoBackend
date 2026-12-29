package ai

import (
	"context"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"os"
)

type Service struct {
}

func (s *Service) GetCommitAnalyze(ctx context.Context, patches string) (string, error) {
	if len(patches) > 1000 {
		patches = patches[:1000]
	}

	client := openai.NewClient(option.WithAPIKey(
		os.Getenv("OPENAI_API_KEY"),
	))

	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModelGPT4o,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("Analyze this code in about 500 characters and in Korean: " + patches),
		},
	})
	if err != nil {
		return "", err
	}

	return resp.Choices[0].Message.Content, nil
}

func NewService() *Service {
	return &Service{}
}
