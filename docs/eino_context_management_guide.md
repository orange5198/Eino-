# Eino框架上下文管理指南

## 目录
1. [简介](#简介)
2. [Eino框架的上下文管理机制](#eino框架的上下文管理机制)
3. [基础Memory组件](#基础memory组件)
4. [Token限制管理](#token限制管理)
5. [Chain组件集成](#chain组件集成)
6. [摘要机制](#摘要机制)
7. [最佳实践](#最佳实践)

## 简介

在使用Eino框架开发AI应用时，有效地管理对话上下文对于保持对话连贯性和控制成本至关重要。本文档详细介绍了Eino框架中的上下文管理方法，包括基础组件使用、自定义实现和最佳实践。

## Eino框架的上下文管理机制

Eino框架提供了多种上下文管理的方法，帮助开发者在保持对话质量的同时控制token使用成本：

1. **基础Memory组件** - 提供简单的消息存储和检索功能
2. **自定义Token限制** - 通过自定义内存管理器控制token使用
3. **Chain组件集成** - 通过ConversationChain等组件自动管理上下文
4. **摘要机制** - 通过生成对话摘要来控制历史长度

## 基础Memory组件

Eino框架提供了内置的Memory组件来管理对话历史：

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

func main() {
    ctx := context.Background()
    
    // 创建模型
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 创建内存管理器
    mem := memory.NewChatMemory()
    
    // 添加系统消息
    mem.AddMessage(model.SystemMessage("你是一个专业的软件工程师，帮助用户解答编程问题。"))
    
    // 添加用户消息
    mem.AddMessage(model.UserMessage("什么是Go语言中的goroutine？"))
    
    // 获取所有消息
    messages := mem.GetMessages()
    
    // 发送给模型
    response, err := chatModel.Generate(ctx, messages)
    if err != nil {
        log.Fatal(err)
    }
    
    // 添加AI回复到历史
    mem.AddMessage(response)
    
    fmt.Printf("AI回复: %s\n", response.Content)
    
    // 继续对话
    mem.AddMessage(model.UserMessage("它和操作系统线程有什么区别？"))
    
    // 获取更新后的历史
    messages = mem.GetMessages()
    
    response, err = chatModel.Generate(ctx, messages)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("AI回复: %s\n", response.Content)
}
```

## Token限制管理

为了控制token使用，可以实现自定义的Token限制内存管理器：

```go
// 自定义带Token限制的内存管理器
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

// 添加消息并管理token数量
func (tlm *TokenLimitedMemory) AddMessage(msg *model.Message) {
    tlm.messages = append(tlm.messages, msg)
    tlm.manageTokens()
}

// 管理token数量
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

// 获取消息历史
func (tlm *TokenLimitedMemory) GetMessages() []*model.Message {
    return tlm.messages
}

// 清除历史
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
```

## Chain组件集成

Eino框架的Chain组件可以自动管理上下文：

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/cloudwego/eino/chains"
    "github.com/cloudwego/eino/components/memory"
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino-ext/components/model/openai"
)

func main() {
    ctx := context.Background()
    
    // 创建模型
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 创建内存组件
    chatMemory := memory.NewChatMemory()
    
    // 设置系统消息
    chatMemory.AddMessage(model.SystemMessage("你是一个专业的软件工程师，帮助用户解答编程问题。"))
    
    // 创建对话链
    conversationChain, err := chains.NewConversationChain(
        chains.WithChatModel(chatModel),
        chains.WithMemory(chatMemory),
    )
    if err != nil {
        log.Fatal(err)
    }
    
    // 进行对话
    resp1, err := conversationChain.Invoke(ctx, "什么是Go语言中的goroutine？")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("第一次回复: %s\n", resp1)
    
    resp2, err := conversationChain.Invoke(ctx, "它和操作系统线程有什么区别？")
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("第二次回复: %s\n", resp2)
}
```

## 摘要机制

通过生成对话摘要来控制历史长度：

```go
// 带摘要功能的上下文管理器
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

// 添加消息
func (sm *SummaryMemory) AddMessage(msg *model.Message) {
    sm.messages = append(sm.messages, msg)
    
    // 检查是否需要生成摘要
    if len(sm.messages) > sm.maxMessages {
        sm.generateSummary()
    }
}

// 生成摘要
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

// 获取消息
func (sm *SummaryMemory) GetMessages() []*model.Message {
    return sm.messages
}

// 清除历史
func (sm *SummaryMemory) Clear() {
    sm.messages = make([]*model.Message, 0)
    sm.summary = ""
}
```

使用示例：

```go
func main() {
    ctx := context.Background()
    
    // 创建模型
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 使用带摘要功能的内存管理器
    summaryMemory := NewSummaryMemory(5, chatModel) // 最多保留5条消息
    
    // 设置系统消息
    summaryMemory.AddMessage(model.SystemMessage("你是一个专业的软件工程师，帮助用户解答编程问题。"))
    
    // 模拟长对话
    questions := []string{
        "什么是Go语言中的goroutine？",
        "它和操作系统线程有什么区别？",
        "如何在Go中正确使用goroutine？",
        "goroutine的调度机制是怎样的？",
        "使用goroutine时需要注意哪些问题？",
        "能给一个实际应用的例子吗？",
    }
    
    for i, question := range questions {
        summaryMemory.AddMessage(model.UserMessage(question))
        
        messages := summaryMemory.GetMessages()
        response, err := chatModel.Generate(ctx, messages)
        if err != nil {
            log.Fatal(err)
        }
        
        summaryMemory.AddMessage(response)
        
        fmt.Printf("第%d轮对话:\n", i+1)
        fmt.Printf("用户: %s\n", question)
        fmt.Printf("AI: %s\n\n", response.Content)
        
        // 显示当前历史消息数量
        fmt.Printf("当前历史消息数量: %d\n\n", len(summaryMemory.GetMessages()))
    }
}
```

## 最佳实践

1. **合理设置Token限制**：根据模型的token限制和应用需求设置合适的上限
2. **保留关键信息**：始终保留系统消息和最近的重要交互
3. **使用摘要技术**：对于长对话，定期生成摘要以减少token使用
4. **监控Token使用**：跟踪实际的token使用情况，优化管理策略
5. **选择合适的策略**：根据应用场景选择合适的上下文管理策略

通过这些方法，您可以有效地管理Eino框架中的对话上下文，在保持对话质量的同时控制成本。