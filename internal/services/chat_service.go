package services

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// ChatService 聊天服务结构体
type ChatService struct {
	model model.ChatModel
}

// NewChatService 创建新的聊天服务实例
func NewChatService(config *openai.Config) (*ChatService, error) {
	ctx := context.Background()

	chatModel, err := openai.NewChatModel(ctx, config)
	if err != nil {
		return nil, err
	}

	return &ChatService{
		model: chatModel,
	}, nil
}

// SendMessage 发送消息并获取回复
func (s *ChatService) SendMessage(ctx context.Context, systemPrompt, userMessage string) (*model.Message, error) {
	messages := []*model.Message{
		model.SystemMessage(systemPrompt),
		model.UserMessage(userMessage),
	}

	response, err := s.model.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	return response, nil
}
