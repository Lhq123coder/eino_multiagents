package model

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"

	"eino-parent-child-demo/internal/config"
)

func NewChatModel(ctx context.Context, cfg *config.Config) (*openai.ChatModel, error) {
	return openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
}
