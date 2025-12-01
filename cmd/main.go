package main

import (
	"context"
	"log"
	"net/http"

	"awesomeProject/internal/handlers"
	"github.com/cloudwego/eino-ext/components/model/openai"
)

func main() {
	// 初始化Eino模型配置
	config := &openai.Config{
		APIKey: "your-api-key-here",
		Model:  "gpt-3.5-turbo",
	}

	// 创建聊天处理器
	chatHandler, err := handlers.NewChatHandler(config)
	if err != nil {
		log.Fatalf("Failed to create chat handler: %v", err)
	}

	// 创建多角色处理器
	multiRoleHandler, err := handlers.NewMultiRoleHandler(config)
	if err != nil {
		log.Fatalf("Failed to create multi-role handler: %v", err)
	}

	// 注册路由
	http.HandleFunc("/chat", chatHandler.HandleChat)
	http.HandleFunc("/multi-role-chat", multiRoleHandler.HandleMultiRoleChat)
	http.HandleFunc("/role-discussion", multiRoleHandler.HandleRoleDiscussion)

	// 启动服务器
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
