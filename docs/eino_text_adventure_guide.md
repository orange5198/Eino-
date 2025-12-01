# Eino框架文字冒险游戏系统开发指南

## 目录
1. [简介](#简介)
2. [基本概念](#基本概念)
3. [系统架构](#系统架构)
4. [实现步骤](#实现步骤)
5. [示例代码](#示例代码)
6. [高级功能](#高级功能)
7. [最佳实践](#最佳实践)

## 简介

本文档详细介绍了如何使用Eino框架构建一个文字冒险游戏系统。通过精心设计的提示词和系统消息，我们可以将AI塑造成一个专业的游戏主持人，为玩家提供沉浸式的游戏体验。

## 基本概念

文字冒险游戏是一种以文字为主要交互方式的游戏类型。玩家通过输入文本指令与游戏世界互动，而AI则负责描述场景、响应玩家行为并推动故事发展。

在Eino框架中，我们通过以下方式实现文字冒险游戏：
- 使用System消息定义游戏规则和AI角色
- 使用User消息传递玩家指令
- 使用Assistant消息记录AI的叙述和反馈

## 系统架构

### 核心组件

1. **游戏引擎** - 管理游戏状态和流程
2. **提示词系统** - 定义AI行为和游戏规则
3. **输入解析器** - 解析玩家指令
4. **叙述生成器** - 生成游戏描述和反馈

### 消息流设计

```
[System Prompt] -> 定义游戏规则和AI角色
     ↓
[Game Setup] -> 设置游戏背景和初始状态
     ↓
[Player Input] -> 玩家输入指令
     ↓
[AI Response] -> AI生成叙述和反馈
     ↓
[Game State Update] -> 更新游戏状态
     ↓
[Player Input] -> 下一轮玩家输入
```

## 实现步骤

### 1. 定义系统角色

首先，我们需要通过System消息为AI定义明确的角色和规则：

```go
systemPrompt := `你是一个专业的文字冒险游戏主持人。你的职责是：
1. 描述游戏场景和环境
2. 响应玩家的行动和选择
3. 推动故事情节发展
4. 维持游戏世界的逻辑一致性

游戏规则：
- 使用生动、富有想象力的语言描述场景
- 根据玩家的选择提供合理的后果
- 保持故事的连贯性和趣味性
- 在关键时刻提供选择选项引导玩家`
```

### 2. 设置游戏背景

通过User消息为游戏设定背景故事：

```go
gameBackground := `你是一名勇敢的冒险者，来到了神秘的暗影森林。
传说这片森林中隐藏着古老的宝藏，但也有无数危险等待着探险者。
你站在森林入口，高大的古树遮天蔽日，前方的小径若隐若现。
你的背包里有：一把生锈的剑、一个水壶、三块干粮。
你准备好了吗？请输入你的第一个行动指令。`
```

### 3. 处理玩家输入

将玩家的指令作为User消息传递给AI：

```go
playerAction := "我小心翼翼地沿着小径前进，同时保持警惕。"
```

### 4. 生成游戏反馈

AI根据之前的对话历史生成相应的游戏反馈：

```go
aiResponse := `你沿着小径缓缓前行，脚下的枯叶发出沙沙声响。
突然，你听到前方传来低沉的咆哮声，似乎有什么东西在靠近。
你握紧了手中的剑，准备应对可能的危险。
你可以选择：
1. 拔出剑准备战斗
2. 躲到旁边的灌木丛中
3. 大声询问是谁在那里
请输入你的选择或自定义行动。`
```

## 示例代码

### 基础文字冒险游戏实现

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino-ext/components/model/openai"
)

// TextAdventureGame 文字冒险游戏结构体
type TextAdventureGame struct {
    model     model.ChatModel
    messages  []*model.Message
    gameState string
}

// NewTextAdventureGame 创建新的文字冒险游戏实例
func NewTextAdventureGame(config *openai.Config) (*TextAdventureGame, error) {
    ctx := context.Background()
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        return nil, err
    }
    
    game := &TextAdventureGame{
        model:     chatModel,
        messages:  make([]*model.Message, 0),
        gameState: "initial",
    }
    
    // 设置系统角色
    systemPrompt := game.getSystemPrompt()
    game.messages = append(game.messages, game.model.SystemMessage(systemPrompt))
    
    // 设置游戏背景
    gameBackground := game.getGameBackground()
    game.messages = append(game.messages, game.model.UserMessage(gameBackground))
    
    return game, nil
}

// getSystemPrompt 获取系统提示词
func (g *TextAdventureGame) getSystemPrompt() string {
    return `你是一个专业的文字冒险游戏主持人。你的职责是：
1. 描述游戏场景和环境，使用生动、富有想象力的语言
2. 响应玩家的行动和选择，提供合理的后果
3. 推动故事情节发展，保持故事的连贯性和趣味性
4. 维持游戏世界的逻辑一致性
5. 在关键时刻提供2-3个选择选项引导玩家
6. 记录游戏状态变化并相应调整叙述风格

游戏规则：
- 每次回复都必须包含场景描述和行动反馈
- 根据玩家的选择调整故事发展方向
- 保持叙述的连贯性，引用之前的关键信息
- 适当加入随机事件增加游戏趣味性
- 当玩家遇到危险时，描述紧张刺激的场面
- 当玩家获得奖励时，详细描述物品的特性和用途`
}

// getGameBackground 获取游戏背景
func (g *TextAdventureGame) getGameBackground() string {
    return `《暗影森林的秘密》

你是一名勇敢的冒险者，来到了神秘的暗影森林。
传说这片森林中隐藏着古老的宝藏，但也有无数危险等待着探险者。
你站在森林入口，高大的古树遮天蔽日，前方的小径若隐若现。
你的背包里有：一把生锈的剑、一个水壶、三块干粮。

森林中弥漫着神秘的气息，你感到既兴奋又紧张。
你的冒险即将开始，输入你的第一个行动指令吧！`
}

// ProcessAction 处理玩家行动
func (g *TextAdventureGame) ProcessAction(action string) (string, error) {
    ctx := context.Background()
    
    // 添加玩家行动到消息历史
    g.messages = append(g.messages, g.model.UserMessage(action))
    
    // 生成AI回复
    response, err := g.model.Generate(ctx, g.messages)
    if err != nil {
        return "", err
    }
    
    // 添加AI回复到消息历史
    g.messages = append(g.messages, response)
    
    return response.Content, nil
}

func main() {
    // 配置模型
    config := &openai.Config{
        APIKey: "your-api-key-here",
        Model:  "gpt-3.5-turbo",
    }
    
    // 创建游戏实例
    game, err := NewTextAdventureGame(config)
    if err != nil {
        log.Fatal(err)
    }
    
    // 获取初始游戏描述
    initialDescription := game.messages[len(game.messages)-1].Content
    fmt.Println("=== 暗影森林的秘密 ===")
    fmt.Println(initialDescription)
    fmt.Println()
    
    // 模拟游戏过程
    actions := []string{
        "我小心翼翼地沿着小径前进，同时保持警惕。",
        "我选择拔出剑准备战斗。",
        "我向左方的灌木丛中冲过去，试图绕到怪物背后。",
    }
    
    for i, action := range actions {
        fmt.Printf("第%d步:\n", i+1)
        fmt.Printf("玩家行动: %s\n", action)
        
        response, err := game.ProcessAction(action)
        if err != nil {
            log.Fatal(err)
        }
        
        fmt.Printf("游戏反馈: %s\n", response)
        fmt.Println()
    }
}
```

### 带有游戏状态管理的高级实现

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    
    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino-ext/components/model/openai"
)

// GameState 游戏状态结构体
type GameState struct {
    PlayerStats   PlayerStats            `json:"player_stats"`
    Inventory     []string               `json:"inventory"`
    Location      string                 `json:"location"`
    Quests        map[string]interface{} `json:"quests"`
    StoryProgress int                    `json:"story_progress"`
}

// PlayerStats 玩家属性
type PlayerStats struct {
    Health    int `json:"health"`
    Magic     int `json:"magic"`
    Strength  int `json:"strength"`
    Dexterity int `json:"dexterity"`
}

// AdvancedTextAdventure 高级文字冒险游戏
type AdvancedTextAdventure struct {
    model     model.ChatModel
    messages  []*model.Message
    gameState GameState
}

// NewAdvancedTextAdventure 创建新的高级文字冒险游戏实例
func NewAdvancedTextAdventure(config *openai.Config) (*AdvancedTextAdventure, error) {
    ctx := context.Background()
    
    chatModel, err := openai.NewChatModel(ctx, config)
    if err != nil {
        return nil, err
    }
    
    // 初始化游戏状态
    gameState := GameState{
        PlayerStats: PlayerStats{
            Health:    100,
            Magic:     50,
            Strength:  10,
            Dexterity: 8,
        },
        Inventory:     []string{"生锈的剑", "水壶", "干粮x3"},
        Location:      "暗影森林入口",
        Quests:        make(map[string]interface{}),
        StoryProgress: 0,
    }
    
    game := &AdvancedTextAdventure{
        model:     chatModel,
        messages:  make([]*model.Message, 0),
        gameState: gameState,
    }
    
    // 设置系统角色和游戏规则
    systemPrompt := game.getAdvancedSystemPrompt()
    game.messages = append(game.messages, game.model.SystemMessage(systemPrompt))
    
    // 设置游戏背景
    gameBackground := game.getAdvancedGameBackground()
    game.messages = append(game.messages, game.model.UserMessage(gameBackground))
    
    return game, nil
}

// getAdvancedSystemPrompt 获取高级系统提示词
func (g *AdvancedTextAdventure) getAdvancedSystemPrompt() string {
    gameStateJSON, _ := json.Marshal(g.gameState)
    
    return fmt.Sprintf(`你是一个专业的文字冒险游戏主持人，需要根据当前游戏状态提供叙述和反馈。

当前游戏状态:
%s

你的职责是：
1. 根据玩家行动更新游戏状态（健康值、物品、位置等）
2. 描述游戏场景和环境，使用生动、富有想象力的语言
3. 响应玩家的行动和选择，提供合理的后果
4. 推动故事情节发展，保持故事的连贯性和趣味性
5. 维持游戏世界的逻辑一致性
6. 在关键时刻提供2-3个选择选项引导玩家

游戏规则：
- 每次回复都必须包含场景描述和行动反馈
- 根据玩家的选择调整故事发展方向
- 保持叙述的连贯性，引用之前的关键信息
- 适当加入随机事件增加游戏趣味性
- 当玩家遇到危险时，描述紧张刺激的场面
- 当玩家获得奖励时，详细描述物品的特性和用途
- 在回复末尾以JSON格式提供更新的游戏状态

输出格式：
[叙述内容]

[游戏状态更新]
{
  "player_stats": {"health": 90, "magic": 50, "strength": 10, "dexterity": 8},
  "inventory": ["生锈的剑", "水壶", "干粮x2", "新获得的物品"],
  "location": "暗影森林深处",
  "quests": {"main_quest": "进行中"},
  "story_progress": 1
}`, string(gameStateJSON))
}

// getAdvancedGameBackground 获取高级游戏背景
func (g *AdvancedTextAdventure) getAdvancedGameBackground() string {
    return `《暗影森林的秘密》

你是一名勇敢的冒险者，来到了神秘的暗影森林。
传说这片森林中隐藏着古老的宝藏，但也有无数危险等待着探险者。
你站在森林入口，高大的古树遮天蔽日，前方的小径若隐若现。

当前状态：
生命值: 100
魔法值: 50
力量: 10
敏捷: 8
背包: 生锈的剑、水壶、干粮x3

森林中弥漫着神秘的气息，你感到既兴奋又紧张。
你的冒险即将开始，输入你的第一个行动指令吧！`
}

// ProcessAction 处理玩家行动
func (g *AdvancedTextAdventure) ProcessAction(action string) (string, error) {
    ctx := context.Background()
    
    // 添加玩家行动到消息历史
    g.messages = append(g.messages, g.model.UserMessage(action))
    
    // 生成AI回复
    response, err := g.model.Generate(ctx, g.messages)
    if err != nil {
        return "", err
    }
    
    // 添加AI回复到消息历史
    g.messages = append(g.messages, response)
    
    return response.Content, nil
}
```

## 高级功能

### 1. 多场景游戏系统

```go
// Scene 场景结构体
type Scene struct {
    ID          string            `json:"id"`
    Title       string            `json:"title"`
    Description string            `json:"description"`
    Exits       map[string]string `json:"exits"` // 方向 -> 场景ID
    Items       []string          `json:"items"`
    NPCs        []string          `json:"npcs"`
}

// World 世界结构体
type World struct {
    Scenes map[string]*Scene `json:"scenes"`
}

// getWorldSystemPrompt 获取世界系统提示词
func (g *AdvancedTextAdventure) getWorldSystemPrompt() string {
    world := g.createGameWorld()
    worldJSON, _ := json.Marshal(world)
    
    return fmt.Sprintf(`你是一个专业的文字冒险游戏主持人，需要根据游戏世界数据提供叙述和反馈。

游戏世界数据:
%s

你的职责是：
1. 根据玩家当前位置描述场景
2. 处理玩家的移动请求
3. 管理场景中的物品和NPC交互
4. 根据玩家行动更新游戏状态
5. 提供合理的行动选项`, string(worldJSON))
}

// createGameWorld 创建游戏世界
func (g *AdvancedTextAdventure) createGameWorld() *World {
    return &World{
        Scenes: map[string]*Scene{
            "forest_entrance": {
                ID:          "forest_entrance",
                Title:       "暗影森林入口",
                Description: "你站在暗影森林的入口，高大的古树遮天蔽日。",
                Exits: map[string]string{
                    "north": "forest_path",
                    "east":  "abandoned_cabin",
                },
                Items: []string{"药草"},
                NPCs:  []string{},
            },
            "forest_path": {
                ID:          "forest_path",
                Title:       "森林小径",
                Description: "一条蜿蜒的小径伸向森林深处，两旁是茂密的灌木丛。",
                Exits: map[string]string{
                    "south": "forest_entrance",
                    "north": "forest_clearing",
                },
                Items: []string{"浆果"},
                NPCs:  []string{"老猎人"},
            },
        },
    }
}
```

### 2. 战斗系统

```go
// CombatSystem 战斗系统提示词
func (g *AdvancedTextAdventure) getCombatSystemPrompt() string {
    return `当玩家遭遇敌人时，启动战斗模式：

战斗规则：
1. 描述敌人的外观和威胁程度
2. 提供战斗选项（攻击、防御、使用物品、逃跑）
3. 根据玩家选择和属性计算战斗结果
4. 更新玩家状态（生命值、物品等）
5. 描述战斗过程和结果

战斗描述要求：
- 使用紧张刺激的语言
- 详细描述攻击动作和效果
- 根据玩家选择提供不同结果
- 战斗胜利后描述战利品
- 战斗失败后描述后果和可能的继续方式`
}
```

## 最佳实践

### 1. 提示词设计原则

- **明确性**：清楚定义AI的角色和职责
- **完整性**：包含所有必要的游戏规则和约束
- **一致性**：保持叙述风格和游戏逻辑的一致性
- **引导性**：在关键时刻提供选择选项引导玩家

### 2. 状态管理

- 及时更新游戏状态并传递给AI
- 在提示词中包含当前状态信息
- 通过JSON格式标准化状态更新

### 3. 性能优化

- 合理控制对话历史长度
- 定期总结和清理过时信息
- 使用缓存机制存储常用描述

### 4. 用户体验

- 提供清晰的行动指导
- 保持叙述的连贯性和沉浸感
- 适当加入随机元素增加趣味性
- 给予玩家足够的选择自由度

通过以上方法，您可以使用Eino框架构建出丰富、有趣的文字冒险游戏系统。关键在于精心设计的提示词和良好的状态管理，让AI能够扮演好游戏主持人的角色，为玩家提供沉浸式的游戏体验。