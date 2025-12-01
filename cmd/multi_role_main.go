package main

import (
	"context"
	"fmt"
	"log"

	"awesomeProject/internal/services"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

func main() {
	// 初始化Eino模型配置
	config := &openai.Config{
		APIKey: "your-api-key-here",
		Model:  "gpt-3.5-turbo",
	}

	// 创建多角色服务
	multiRoleService, err := services.NewMultiRoleService(config)
	if err != nil {
		log.Fatalf("Failed to create multi-role service: %v", err)
	}

	// 示例1: 按顺序发送不同身份的消息
	fmt.Println("=== 示例1: 按顺序发送不同身份的消息 ===")
	example1(context.Background(), multiRoleService)

	// 示例2: 模拟多角色讨论
	fmt.Println("\n=== 示例2: 模拟多角色讨论 ===")
	example2(context.Background(), multiRoleService)
}

// example1 演示如何按顺序发送不同身份的消息
func example1(ctx context.Context, svc *services.MultiRoleService) {
	roleMessages := []services.RoleMessage{
		{
			Role:    "system",
			Content: "你是一个经验丰富的软件架构师，请以专业的角度回答问题。",
		},
		{
			Role:    "user",
			Content: "我们正在设计一个微服务架构，在服务间通信时应该选择同步还是异步方式？",
		},
		{
			Role:    "assistant",
			Content: "对于微服务架构，我建议在大多数情况下使用异步通信方式，因为它能提高系统的可扩展性和容错性。",
		},
		{
			Role:    "user",
			Content: "那在哪些具体场景下应该使用同步通信呢？",
		},
	}

	response, err := svc.SendMultiRoleMessages(ctx, roleMessages)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	fmt.Printf("架构师回答: %s\n", response.Content)
}

// example2 演示如何模拟多角色讨论
func example2(ctx context.Context, svc *services.MultiRoleService) {
	roles := []string{"技术专家", "产品经理", "运维工程师"}
	topics := []string{"是否应该引入新技术框架"}

	responses, err := svc.SimulateRoleConversation(ctx, roles, topics)
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	for i, response := range responses {
		fmt.Printf("%s观点: %s\n", roles[i], response.Content)
	}
}
