package ai

import (
	"context"
	"fmt"
	"linkedin-bot/ai/prompt"
	"linkedin-bot/config"
	"linkedin-bot/state"

	"github.com/anthropics/anthropic-sdk-go"
)

type TokenUsage struct {
	InputToken  int64
	OutputToken int64
	TotalToken  int64
}

type GeneratedResponse struct {
	*TokenUsage
	Content string
}

func GeneratePost(path string, env *config.Env, selectedSeries ...*state.Series) (GeneratedResponse, error) {

	client := NewClaudeClient(env.AnthropicAPIKey)

	contextOutput, promptText := prompt.BuildPrompt(path, selectedSeries...)

	if len(contextOutput) > 18000 {
		contextOutput = contextOutput[:18000] + "\n... [context truncated]"
	}

	// fmt.Println("=== CONTEXT OUTPUT ===")
	// fmt.Println(contextOutput)

	fullPrompt := fmt.Sprintf(`%s

=== PROJECT CONTEXT ===
%s`, promptText, contextOutput)

	resp, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5,
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock(fullPrompt),
			),
		},
	})

	if err != nil {
		return GeneratedResponse{}, err
	}

	tokenUsage := TokenUsage{
		InputToken:  resp.Usage.InputTokens,
		OutputToken: resp.Usage.OutputTokens,
		TotalToken:  resp.Usage.InputTokens + resp.Usage.OutputTokens,
	}

	// Print the actual response
	for _, content := range resp.Content {
		if content.Type == "text" {
			// fmt.Println(content.Text)
			return GeneratedResponse{
				TokenUsage: &tokenUsage,
				Content:    content.Text,
			}, nil
		}
	}
	return GeneratedResponse{}, nil
}
