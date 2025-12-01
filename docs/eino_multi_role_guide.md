1# Eino框架多角色对话开发指南

## 目录
1. [简介](#简介)
2. [基本概念](#基本概念)
3. [消息角色类型](#消息角色类型)
4. [实现多角色对话](#实现多角色对话)
5. [示例代码](#示例代码)
6. [高级用法](#高级用法)
7. [API接口](#api接口)
8. [最佳实践](#最佳实践)

## 简介

本文档详细介绍了如何在Eino框架中实现多角色对话功能。通过合理组织不同角色的消息，您可以构建复杂的对话场景，如角色扮演、会议讨论、辩论等。

## 基本概念

在Eino框架中，对话是通过一系列消息构建的。每条消息都有一个角色(Role)和内容(Content)。通过按顺序排列这些消息，可以为模型提供上下文，使其能够生成适当的响应。

## 消息角色类型

Eino框架支持以下几种标准角色类型：

### 1. System (系统角色)
- 用途：设定AI的行为准则和角色定位
- 特点：通常在对话开始时定义，指导整个对话的方向

```go
systemMsg := model.SystemMessage("你是一个经验丰富的软件架构师，请以专业的角度回答问题。")
```

### 2. User (用户角色)
- 用途：代表用户输入的问题或指令
- 特点：触发AI生成回复的主要因素

```go
userMsg := model.UserMessage("微服务架构有什么优缺点？")
```

### 3. Assistant (助手角色)
- 用途：代表AI的回复内容
- 特点：在多轮对话中保留历史回复，构建对话上下文

```go
assistantMsg := model.AssistantMessage("微服务架构的优点包括...")
```

## 实现多角色对话

### 方法一：顺序构建消息列表

```go
messages := []*model.Message{
    model.SystemMessage("你是一个经验丰富的软件架构师，请以专业的角度回答问题。"),
    model.UserMessage("微服务架构有什么优缺点？"),
    model.AssistantMessage("微服务架构的优点包括..."),
    model.UserMessage("那在什么场景下不适合使用微服务？"),
}
```

### 方法二：动态构建消息列表

```go
var messages []*model.Message

// 添加系统消息
messages = append(messages, model.SystemMessage("你是一个专业的技术顾问"))

// 添加用户问题
messages = append(messages, model.UserMessage("如何选择合适的数据库？"))

// 获取AI回复
response, err := chatModel.Generate(ctx, messages)
if err != nil {
    // 错误处理
}

// 将回复加入消息历史
messages = append(messages, response)

// 继续下一轮对话
messages = append(messages, model.UserMessage("能详细说明一下NoSQL数据库的选择标准吗？"))
```

## 示例代码

### 基础多角色对话示例

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino-ext/components/model/openai"
)

func main() {
    ctx := context.Background()
    
    // 配置模型
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    // 创建模型实例
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 构建多角色对话
    messages := []*model.Message{
        chatModel.SystemMessage("你是一个经验丰富的软件工程师，请以专业的角度回答问题。"),
        chatModel.UserMessage("什么是Go语言的goroutine？"),
        chatModel.AssistantMessage("Goroutine是Go语言中轻量级的线程，由Go运行时管理..."),
        chatModel.UserMessage("它与操作系统线程有什么区别？"),
    }
    
    // 生成回复
    response, err := chatModel.Generate(ctx, messages)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("AI回复: %s\n", response.Content)
}
```

### 复杂角色扮演示例

```go
func simulateTechnicalInterview() {
    ctx := context.Background()
    
    // 配置模型
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    // 创建模型实例
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 模拟技术面试场景
    interviewMessages := []*model.Message{
        chatModel.SystemMessage("你是Google的技术面试官，正在进行一场系统设计面试。请逐步提问并评估候选人的回答。"),
        chatModel.UserMessage("候选人您好，请先简单介绍一下自己。"),
        chatModel.AssistantMessage("您好，我是候选人张三，有5年Go语言开发经验..."),
        chatModel.UserMessage("很好，我们现在来进行系统设计题目。请设计一个短网址服务。"),
    }
    
    // 面试官提问
    response, err := chatModel.Generate(ctx, interviewMessages)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("面试官: %s\n", response.Content)
    
    // 可以继续添加候选人的回答和面试官的后续问题
}
```

## 高级用法

### 1. 多角色讨论模拟

```go
type RolePlayer struct {
    Name    string
    Role    string
    Model   model.ChatModel
}

func (rp *RolePlayer) Respond(ctx context.Context, messages []*model.Message) (*model.Message, error) {
    // 为每个角色添加特定的系统消息
    roleSpecificMessages := append([]*model.Message{
        rp.Model.SystemMessage(fmt.Sprintf("你是%s，角色是%s。请以该身份回应讨论。", rp.Name, rp.Role)),
    }, messages...)
    
    return rp.Model.Generate(ctx, roleSpecificMessages)
}

func simulatePanelDiscussion() {
    ctx := context.Background()
    
    // 创建不同角色的参与者
    players := []RolePlayer{
        {
            Name: "张教授",
            Role: "计算机科学教授",
            Model: createModel("gpt-4"), // 可以为不同角色使用不同模型
        },
        {
            Name: "李工程师",
            Role: "资深软件工程师",
            Model: createModel("gpt-3.5-turbo"),
        },
        {
            Name: "王学生",
            Role: "计算机专业研究生",
            Model: createModel("gpt-3.5-turbo"),
        },
    }
    
    // 讨论主题
    topic := "人工智能对未来软件开发的影响"
    
    // 初始化讨论
    discussion := []*model.Message{
        players[0].Model.UserMessage(fmt.Sprintf("大家好，今天我们讨论的主题是：%s", topic)),
    }
    
    // 每个角色轮流发言
    for _, player := range players {
        response, err := player.Respond(ctx, discussion)
        if err != nil {
            log.Printf("Error getting response from %s: %v", player.Name, err)
            continue
        }
        
        discussion = append(discussion, response)
        fmt.Printf("%s: %s\n\n", player.Name, response.Content)
    }
}
```

### 2. 带有情感色彩的对话

```go
func emotionalConversation() {
    ctx := context.Background()
    
    config := &openai.Config{
        APIKey: "your-api-key",
        Model:  "gpt-3.5-turbo",
    }
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 带有情感色彩的对话
    emotionalMessages := []*model.Message{
        chatModel.SystemMessage("你是一个富有同理心的心理咨询师，请温和地回应来访者。"),
        chatModel.UserMessage("最近工作压力很大，经常失眠，感觉快要崩溃了。"),
        chatModel.AssistantMessage("我能理解您现在的感受，工作压力确实会对身心造成很大影响..."),
        chatModel.UserMessage("我不知道该怎么办，感觉自己很失败。"),
    }
    
    response, err := chatModel.Generate(ctx, emotionalMessages)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("心理咨询师: %s\n", response.Content)
}
```

## API接口

### 多角色对话API

#### 请求地址
```
POST /multi-role-chat
```

#### 请求参数
```json
{
  "messages": [
    {
      "role": "system",
      "content": "对话的系统设定"
    },
    {
      "role": "user",
      "content": "用户的输入"
    },
    {
      "role": "assistant",
      "content": "AI的回复"
    }
  ]
}
```

#### 响应结果
```json
{
  "response": "AI的回复内容"
}
```

### 角色讨论API

#### 请求地址
```
POST /role-discussion
```

#### 请求参数
```json
{
  "roles": ["技术专家", "产品经理", "运维工程师"],
  "topics": ["是否应该引入新技术框架"]
}
```

#### 响应结果
```json
{
  "responses": [
    "技术专家的观点...",
    "产品经理的观点...",
    "运维工程师的观点..."
  ]
}
```

## 最佳实践

### 1. 合理使用System消息
- 在对话开始时设定清晰的角色和行为准则
- 避免过于复杂的系统指令，以免混淆模型

### 2. 维护对话历史
- 适当保留重要的对话历史，以维持上下文连贯性
- 避免过长的对话历史，可能导致重要信息被稀释

### 3. 角色一致性
- 确保每个角色的行为和语言风格保持一致
- 可以为不同角色使用不同的模型配置

### 4. 错误处理
- 始终处理API调用可能出现的错误
- 为用户提供友好的错误提示

### 5. 性能优化
- 对于长对话历史，考虑使用摘要或关键信息提取
- 合理控制消息列表长度，避免超出模型上下文限制

通过以上指南，您可以在Eino框架中有效地实现和管理多角色对话系统，创建更加丰富和有趣的AI应用。