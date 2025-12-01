package handlers

import (
	"encoding/json"
	"net/http"

	"awesomeProject/internal/services"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// MultiRoleRequest 多角色请求结构体
type MultiRoleRequest struct {
	Messages []services.RoleMessage `json:"messages"`
}

// MultiRoleResponse 多角色响应结构体
type MultiRoleResponse struct {
	Response string `json:"response"`
}

// RoleDiscussionRequest 角色讨论请求结构体
type RoleDiscussionRequest struct {
	Roles  []string `json:"roles"`
	Topics []string `json:"topics"`
}

// RoleDiscussionResponse 角色讨论响应结构体
type RoleDiscussionResponse struct {
	Responses []string `json:"responses"`
}

// MultiRoleHandler 多角色处理器结构体
type MultiRoleHandler struct {
	multiRoleService *services.MultiRoleService
}

// NewMultiRoleHandler 创建新的多角色处理器实例
func NewMultiRoleHandler(config *openai.Config) (*MultiRoleHandler, error) {
	multiRoleService, err := services.NewMultiRoleService(config)
	if err != nil {
		return nil, err
	}

	return &MultiRoleHandler{
		multiRoleService: multiRoleService,
	}, nil
}

// HandleMultiRoleChat 处理多角色聊天请求
func (h *MultiRoleHandler) HandleMultiRoleChat(w http.ResponseWriter, r *http.Request) {
	var req MultiRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	response, err := h.multiRoleService.SendMultiRoleMessages(ctx, req.Messages)
	if err != nil {
		http.Error(w, "Failed to generate response", http.StatusInternalServerError)
		return
	}

	resp := MultiRoleResponse{
		Response: response.Content,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleRoleDiscussion 处理角色讨论请求
func (h *MultiRoleHandler) HandleRoleDiscussion(w http.ResponseWriter, r *http.Request) {
	var req RoleDiscussionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	responses, err := h.multiRoleService.SimulateRoleConversation(ctx, req.Roles, req.Topics)
	if err != nil {
		http.Error(w, "Failed to generate discussion", http.StatusInternalServerError)
		return
	}

	// 提取响应内容
	responseContents := make([]string, len(responses))
	for i, response := range responses {
		responseContents[i] = response.Content
	}

	resp := RoleDiscussionResponse{
		Responses: responseContents,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
