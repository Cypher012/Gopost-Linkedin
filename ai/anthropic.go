package ai

import (
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

func NewClaudeClient(apiKey string) anthropic.Client {
	return anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)
}

// message, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
// 		Model:     anthropic.ModelClaudeHaiku4_5,
// 		MaxTokens: 1024,
// 		Messages: []anthropic.MessageParam{
// 			anthropic.NewUserMessage(
// 				anthropic.NewTextBlock("Hello Claude"),
// 			),
// 		},
// 	})
//
//

// if err != nil {
// 	log.Fatal(err)
// }

// fmt.Println(message.Content[0].Text)
