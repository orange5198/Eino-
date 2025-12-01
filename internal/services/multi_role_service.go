package services

import (
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// RoleMessage 定义角色消息结构
type RoleMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// MultiRoleService 多角色服务结构体
type MultiRoleService struct {
	model model.ChatModel
}

// NewMultiRoleService 创建新的多角色服务实例
func NewMultiRoleService(config *openai.Config) (*MultiRoleService, error) {
	ctx := context.Background()

	chatModel, err := openai.NewChatModel(ctx, config)
	if err != nil {
		return nil, err
	}

	return &MultiRoleService{
		model: chatModel,
	}, nil
}

// SendMultiRoleMessages 发送多角色消息并获取回复
func (s *MultiRoleService) SendMultiRoleMessages(ctx context.Context, roleMessages []RoleMessage) (*model.Message, error) {
	// 构建消息列表
	messages := make([]*model.Message, len(roleMessages))

	for i, rm := range roleMessages {
		switch rm.Role {
		case "system":
			messages[i] = model.SystemMessage(rm.Content)
		case "user":
			messages[i] = model.UserMessage(rm.Content)
		case "assistant":
			messages[i] = model.AssistantMessage(rm.Content)
		default:
			// 默认当作user消息处理
			messages[i] = model.UserMessage(rm.Content)
		}
	}

	response, err := s.model.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// SimulateRoleConversation 模拟多角色对话
func (s *MultiRoleService) SimulateRoleConversation(ctx context.Context, roles []string, topics []string) ([]*model.Message, error) {
	var conversation []*model.Message
	var responses []*model.Message

	// 设置系统角色
	systemMsg := model.SystemMessage("你是一个专业的讨论小组成员，请根据不同角色的观点进行回应")
	conversation = append(conversation, systemMsg)

	// 添加初始话题
	userMsg := model.UserMessage("今天我们讨论的主题是：" + topics[0])
	conversation = append(conversation, userMsg)

	// 每个角色轮流发言
	for _, role := range roles {
		// 添加角色标识消息
		roleMsg := model.UserMessage("现在请[" + role + "]发表观点：")
		conversation = append(conversation, roleMsg)

		// 生成回复
		response, err := s.model.Generate(ctx, conversation)
		if err != nil {
			return nil, err
		}

		responses = append(responses, response)
		conversation = append(conversation, response)
	}

	return responses, nil
}
