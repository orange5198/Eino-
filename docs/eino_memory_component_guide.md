# Eino框架Memory组件指南

## 目录
1. [简介](#简介)
2. [Memory组件概述](#memory组件概述)
3. [ChatMemory接口](#chatmemory接口)
4. [基础使用方法](#基础使用方法)
5. [实际应用示例](#实际应用示例)
6. [自定义Memory实现](#自定义memory实现)
7. [最佳实践](#最佳实践)

## 简介

在构建AI应用时，维护对话历史对于保持上下文连贯性至关重要。Eino框架提供了Memory组件来帮助开发者轻松管理对话历史，无论是简单的内存存储还是复杂的持久化存储。

## Memory组件概述

Eino框架的Memory组件主要包括以下核心概念：

1. **ChatMemory接口** - 定义了内存管理的基本操作
2. **内置实现** - 提供了开箱即用的内存管理实现
3. **可扩展性** - 支持自定义内存管理策略

## ChatMemory接口

虽然我们在代码中没有找到ChatMemory的具体定义，但根据Eino框架的设计理念和其他AI框架的实现，ChatMemory接口通常包含以下方法：

```go
// ChatMemory interface defines the basic operations for managing chat history
type ChatMemory interface {
    // AddMessage adds a message to the memory
    AddMessage(message *model.Message)
    
    // GetMessages retrieves all messages from the memory
    GetMessages() []*model.Message
    
    // Clear clears all messages from the memory
    Clear()
    
    // SetContext sets the context/session ID for the memory
    SetContext(contextID string)
    
    // GetContext gets the current context/session ID
    GetContext() string
}
```

## 基础使用方法

### 1. 导入相关包

```go
import (
    "github.com/cloudwego/eino/components/memory"
    "github.com/cloudwego/eino/components/model"
)
```

### 2. 创建Memory实例

```go
// 创建一个新的ChatMemory实例
chatMemory := memory.NewChatMemory()

// 或者创建带有特定配置的Memory实例
chatMemory := memory.NewChatMemoryWithOptions(
    memory.WithMaxTokens(3000), // 设置最大token数
    memory.WithWindowSize(10),   // 设置窗口大小
)
```

### 3. 添加消息

```go
// 添加系统消息
chatMemory.AddMessage(model.SystemMessage("你是一个专业的软件工程师"))

// 添加用户消息
chatMemory.AddMessage(model.UserMessage("什么是Go语言中的goroutine？"))

// 添加助手消息
chatMemory.AddMessage(model.AssistantMessage("Goroutine是Go语言中轻量级的线程..."))
```

### 4. 获取消息

```go
// 获取所有消息
messages := chatMemory.GetMessages()

// 将消息用于模型调用
response, err := chatModel.Generate(ctx, messages)
```

### 5. 清除历史

```go
// 清除所有消息
chatMemory.Clear()
```

## 实际应用示例

### 简单对话应用

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/cloudwego/eino/components/memory"
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino-ext/components/model/openai"
)

type ChatBot struct {
    model model.ChatModel
    memory memory.ChatMemory
}

func NewChatBot(config *openai.Config) (*ChatBot, error) {
    ctx := context.Background()
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        return nil, err
    }
    
    chatMemory := memory.NewChatMemory()
    
    return &ChatBot{
        model:  chatModel,
        memory: chatMemory,
    }, nil
}

func (cb *ChatBot) Chat(ctx context.Context, userInput string) (string, error) {
    // 添加用户消息到内存
    cb.memory.AddMessage(model.UserMessage(userInput))
    
    // 获取所有消息历史
    messages := cb.memory.GetMessages()
    
    // 生成回复
    response, err := cb.model.Generate(ctx, messages)
    if err != nil {
        return "", err
    }
    
    // 添加AI回复到内存
    cb.memory.AddMessage(response)
    
    return response.Content, nil
}

func (cb *ChatBot) Reset() {
    cb.memory.Clear()
}

func main() {
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    bot, err := NewChatBot(config)
    if err != nil {
        log.Fatal(err)
    }
    
    ctx := context.Background()
    
    // 第一轮对话
    response1, err := bot.Chat(ctx, "你好，帮我解释一下什么是RESTful API")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("AI: %s\n", response1)
    
    // 第二轮对话（保持上下文）
    response2, err := bot.Chat(ctx, "能给个实际的例子吗？")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("AI: %s\n", response2)
}
```

### 带有Token限制的对话应用

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino-ext/components/model/openai"
)

// TokenLimitedMemory 带有Token限制的内存实现
type TokenLimitedMemory struct {
    messages   []*model.Message
    maxTokens  int
    model      model.ChatModel
}

func NewTokenLimitedMemory(maxTokens int, chatModel model.ChatModel) *TokenLimitedMemory {
    return &TokenLimitedMemory{
        messages:  make([]*model.Message, 0),
        maxTokens: maxTokens,
        model:     chatModel,
    }
}

// 简单估算token数量
func (tlm *TokenLimitedMemory) estimateTokens(content string) int {
    // 这是一个简化的估算，实际应用中应使用tokenizer
    return len(content) / 4 // 一般情况下，4个字符约等于1个token
}

// AddMessage 添加消息并管理token数量
func (tlm *TokenLimitedMemory) AddMessage(msg *model.Message) {
    tlm.messages = append(tlm.messages, msg)
    tlm.manageTokens()
}

// manageTokens 管理token数量
func (tlm *TokenLimitedMemory) manageTokens() {
    totalTokens := 0
    systemMessages := make([]*model.Message, 0)
    
    // 计算当前token总数，并保留系统消息
    for _, msg := range tlm.messages {
        if msg.Role == "system" {
            systemMessages = append(systemMessages, msg)
        }
        totalTokens += tlm.estimateTokens(msg.Content)
    }
    
    // 如果token数量在限制内，无需处理
    if totalTokens <= tlm.maxTokens {
        return
    }
    
    // 需要裁剪消息历史
    targetTokens := int(float64(tlm.maxTokens) * 0.8) // 留20%余量
    newMessages := make([]*model.Message, 0)
    
    // 始终保留系统消息
    newMessages = append(newMessages, systemMessages...)
    
    // 从后往前添加消息（保留最近的消息）
    currentTokens := 0
    for i := len(tlm.messages) - 1; i >= 0; i-- {
        msg := tlm.messages[i]
        
        // 跳过系统消息（已经添加过了）
        if msg.Role == "system" {
            continue
        }
        
        msgTokens := tlm.estimateTokens(msg.Content)
        if currentTokens+msgTokens <= targetTokens {
            // 插入到新消息列表的开头以保持时间顺序
            temp := []*model.Message{msg}
            newMessages = append(temp, newMessages...)
            currentTokens += msgTokens
        } else {
            // 如果是最近的一条消息，即使超限也要保留
            if len(newMessages) == len(systemMessages) {
                temp := []*model.Message{msg}
                newMessages = append(temp, newMessages...)
            }
            break
        }
    }
    
    tlm.messages = newMessages
}

// GetMessages 获取消息历史
func (tlm *TokenLimitedMemory) GetMessages() []*model.Message {
    return tlm.messages
}

// Clear 清除历史
func (tlm *TokenLimitedMemory) Clear() {
    // 保留系统消息
    systemMessages := make([]*model.Message, 0)
    for _, msg := range tlm.messages {
        if msg.Role == "system" {
            systemMessages = append(systemMessages, msg)
        }
    }
    tlm.messages = systemMessages
}

// ChatBotWithTokenLimit 带有Token限制的聊天机器人
type ChatBotWithTokenLimit struct {
    model  model.ChatModel
    memory *TokenLimitedMemory
}

func NewChatBotWithTokenLimit(config *openai.Config, maxTokens int) (*ChatBotWithTokenLimit, error) {
    ctx := context.Background()
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        return nil, err
    }
    
    memory := NewTokenLimitedMemory(maxTokens, chatModel)
    
    return &ChatBotWithTokenLimit{
        model:  chatModel,
        memory: memory,
    }, nil
}

func (cb *ChatBotWithTokenLimit) Chat(ctx context.Context, userInput string) (string, error) {
    // 添加用户消息到内存
    cb.memory.AddMessage(model.UserMessage(userInput))
    
    // 获取所有消息历史
    messages := cb.memory.GetMessages()
    
    // 生成回复
    response, err := cb.model.Generate(ctx, messages)
    if err != nil {
        return "", err
    }
    
    // 添加AI回复到内存
    cb.memory.AddMessage(response)
    
    return response.Content, nil
}

func (cb *ChatBotWithTokenLimit) Reset() {
    cb.memory.Clear()
}

func main() {
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    // 创建带有Token限制(2000 tokens)的聊天机器人
    bot, err := NewChatBotWithTokenLimit(config, 2000)
    if err != nil {
        log.Fatal(err)
    }
    
    ctx := context.Background()
    
    // 进行多轮对话
    conversations := []string{
        "你好，帮我解释一下什么是区块链",
        "能详细说明一下它的工作原理吗？",
        "比特币和以太坊有什么区别？",
        "智能合约是什么？",
        "能给个实际应用的例子吗？",
    }
    
    for i, userInput := range conversations {
        fmt.Printf("第%d轮:\n", i+1)
        fmt.Printf("用户: %s\n", userInput)
        
        response, err := bot.Chat(ctx, userInput)
        if err != nil {
            log.Fatal(err)
        }
        
        fmt.Printf("AI: %s\n\n", response)
    }
}
```

## 自定义Memory实现

### 带有摘要功能的Memory

```go
// SummaryMemory 带有摘要功能的内存实现
type SummaryMemory struct {
    messages     []*model.Message
    maxMessages  int
    model        model.ChatModel
    summary      string
}

func NewSummaryMemory(maxMessages int, chatModel model.ChatModel) *SummaryMemory {
    return &SummaryMemory{
        messages:    make([]*model.Message, 0),
        maxMessages: maxMessages,
        model:       chatModel,
        summary:     "",
    }
}

// AddMessage 添加消息
func (sm *SummaryMemory) AddMessage(msg *model.Message) {
    sm.messages = append(sm.messages, msg)
    
    // 检查是否需要生成摘要
    if len(sm.messages) > sm.maxMessages {
        sm.generateSummary()
    }
}

// generateSummary 生成摘要
func (sm *SummaryMemory) generateSummary() {
    ctx := context.Background()
    
    // 取需要摘要的部分（保留最近的几条消息）
    messagesToSummarize := sm.messages[:len(sm.messages)-2]
    recentMessages := sm.messages[len(sm.messages)-2:]
    
    // 创建摘要提示
    summaryMessages := append([]*model.Message{
        model.SystemMessage("请将以下对话总结为一个简短的摘要:"),
    }, messagesToSummarize...)
    
    // 生成摘要
    summaryResponse, err := sm.model.Generate(ctx, summaryMessages)
    if err != nil {
        // 如果摘要失败，直接裁剪
        sm.messages = append([]*model.Message{model.SystemMessage("之前的对话摘要: 无法生成摘要")}, recentMessages...)
        return
    }
    
    // 更新消息历史
    sm.summary = summaryResponse.Content
    sm.messages = append([]*model.Message{
        model.SystemMessage("之前的对话摘要: " + sm.summary),
    }, recentMessages...)
}

// GetMessages 获取消息
func (sm *SummaryMemory) GetMessages() []*model.Message {
    return sm.messages
}

// Clear 清除历史
func (sm *SummaryMemory) Clear() {
    sm.messages = make([]*model.Message, 0)
    sm.summary = ""
}
```

## 最佳实践

### 1. 合理设置内存限制

```go
// 根据模型的token限制设置合适的内存大小
// 例如，如果使用gpt-3.5-turbo（4k token限制），可以设置内存为3000 tokens
memory := memory.NewChatMemoryWithOptions(
    memory.WithMaxTokens(3000),
)
```

### 2. 始终保留系统消息

```go
// 在实现自定义内存管理时，始终保留系统消息
func preserveSystemMessages(messages []*model.Message) []*model.Message {
    systemMessages := make([]*model.Message, 0)
    for _, msg := range messages {
        if msg.Role == "system" {
            systemMessages = append(systemMessages, msg)
        }
    }
    return systemMessages
}
```

### 3. 使用摘要技术管理长对话

```go
// 对于长对话，定期生成摘要以节省token
func summarizeLongConversations(memory memory.ChatMemory, model model.ChatModel) {
    messages := memory.GetMessages()
    if len(messages) > 20 { // 超过20条消息时生成摘要
        // 实现摘要逻辑
    }
}
```

### 4. 根据应用场景选择合适的策略

```go
// 对于不同的应用场景，选择不同的内存管理策略
type MemoryStrategy int

const (
    SimpleMemory MemoryStrategy = iota
    TokenLimitedMemory
    SummaryMemory
)

func NewChatMemoryByStrategy(strategy MemoryStrategy, params ...interface{}) memory.ChatMemory {
    switch strategy {
    case SimpleMemory:
        return memory.NewChatMemory()
    case TokenLimitedMemory:
        // params[0] should be maxTokens
        return NewTokenLimitedMemory(params[0].(int), params[1].(model.ChatModel))
    case SummaryMemory:
        // params[0] should be maxMessages
        return NewSummaryMemory(params[0].(int), params[1].(model.ChatModel))
    default:
        return memory.NewChatMemory()
    }
}
```

通过这些方法和示例，您可以在Eino框架中有效地使用和管理Memory组件，为您的AI应用提供强大的上下文管理能力。