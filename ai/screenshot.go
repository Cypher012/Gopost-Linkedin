package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"linkedin-bot/config"
	"linkedin-bot/state"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
)

type screenshotSelectionResponse struct {
	Screenshots []state.SelectedScreenshot `json:"screenshots"`
}

func SelectScreenshots(post string, candidates []state.ScreenshotCandidate, env *config.Env) ([]state.SelectedScreenshot, error) {
	prompt := buildScreenshotSelectionPrompt(post, candidates)

	responseText, err := callClaudeForScreenshotSelection(prompt, env)
	if err != nil {
		return nil, err
	}

	var parsed screenshotSelectionResponse
	if err := json.Unmarshal([]byte(extractJSONObject(responseText)), &parsed); err != nil {
		return nil, err
	}

	return parsed.Screenshots, nil
}

func extractJSONObject(text string) string {
	text = strings.TrimSpace(text)

	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start == -1 || end == -1 || end < start {
		return text
	}

	return text[start : end+1]
}

func callClaudeForScreenshotSelection(promptText string, env *config.Env) (string, error) {
	client := NewClaudeClient(env.AnthropicAPIKey)

	resp, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeHaiku4_5,
		MaxTokens: 800,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock(promptText),
			),
		},
	})
	if err != nil {
		return "", err
	}

	for _, content := range resp.Content {
		if content.Type == "text" {
			return content.Text, nil
		}
	}

	return "", fmt.Errorf("claude returned no text content")
}

func buildScreenshotSelectionPrompt(post string, candidates []state.ScreenshotCandidate) string {
	data, _ := json.MarshalIndent(candidates, "", "  ")

	return fmt.Sprintf(`# Role
You select code screenshots that support a LinkedIn post.

# Task
Choose 1 to 3 screenshot candidates that best support the post.

# Rules
- Only choose candidate IDs from the provided list.
- Prefer code that visually explains the main point of the post.
- Avoid generated files, docs, lockfiles, config-only changes, and noisy files.
- Avoid selecting multiple screenshots that show the same idea.
- If no candidate is useful, return an empty screenshots array.
- Return strict JSON only. No markdown.

# JSON shape
{
  "screenshots": [
    {
      "candidate_id": "candidate_1",
      "priority": 1,
      "caption": "Short caption",
      "reason": "Why this screenshot supports the post"
    }
  ]
}

# LinkedIn Post
%s

# Candidates
%s
`, post, string(data))
}
