package handlers

import (
	"encoding/json"
	"net/http"

	"awesomeProject/internal/services"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// ChatRequest 聊天请求结构体
type ChatRequest struct {
	SystemPrompt string `json:"system_prompt"`
	UserMessage  string `json:"user_message"`
}

// ChatResponse 聊天响应结构体
type ChatResponse struct {
	Response string `json:"response"`
}

// ChatHandler 聊天处理器结构体
type ChatHandler struct {
	chatService *services.ChatService
}

// NewChatHandler 创建新的聊天处理器实例
func NewChatHandler(config *openai.Config) (*ChatHandler, error) {
	chatService, err := services.NewChatService(config)
	if err != nil {
		return nil, err
	}

	return &ChatHandler{
		chatService: chatService,
	}, nil
}

// HandleChat 处理聊天请求
func (h *ChatHandler) HandleChat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	response, err := h.chatService.SendMessage(ctx, req.SystemPrompt, req.UserMessage)
	if err != nil {
		http.Error(w, "Failed to generate response", http.StatusInternalServerError)
		return
	}

	resp := ChatResponse{
		Response: response.Content,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
