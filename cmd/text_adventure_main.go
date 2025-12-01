package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// TextAdventureGame 文字冒险游戏结构体
type TextAdventureGame struct {
	model    model.ChatModel
	messages []*model.Message
}

// NewTextAdventureGame 创建新的文字冒险游戏实例
func NewTextAdventureGame(config *openai.Config) (*TextAdventureGame, error) {
	ctx := context.Background()

	chatModel, err := openai.NewChatModel(ctx, config)
	if err != nil {
		return nil, err
	}

	game := &TextAdventureGame{
		model:    chatModel,
		messages: make([]*model.Message, 0),
	}

	// 设置系统角色
	systemPrompt := game.getSystemPrompt()
	game.messages = append(game.messages, model.SystemMessage(systemPrompt))

	// 设置游戏背景
	gameBackground := game.getGameBackground()
	game.messages = append(game.messages, model.UserMessage(gameBackground))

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

游戏规则：
- 使用第二人称叙述（"你"）
- 每次回复都必须包含场景描述和行动反馈
- 根据玩家的选择调整故事发展方向
- 保持叙述的连贯性，引用之前的关键信息
- 适当加入随机事件增加游戏趣味性
- 当玩家遇到危险时，描述紧张刺激的场面
- 当玩家获得奖励时，详细描述物品的特性和用途
- 避免重复使用相同的描述词汇
- 每次回复结尾提供行动建议`
}

// getGameBackground 获取游戏背景
func (g *TextAdventureGame) getGameBackground() string {
	return `《暗影森林的秘密》

你是一名勇敢的冒险者，来到了神秘的暗影森林。
传说这片森林中隐藏着古老的宝藏，但也有无数危险等待着探险者。
你站在森林入口，高大的古树遮天蔽日，前方的小径若隐若现。
你的背包里有：一把生锈的剑、一个水壶、三块干粮。

森林中弥漫着神秘的气息，树叶在微风中沙沙作响，偶尔传来远处不知名动物的叫声。
你感到既兴奋又紧张，这可能是一次改变命运的冒险。

你的冒险即将开始，请输入你的第一个行动指令吧！`
}

// ProcessAction 处理玩家行动
func (g *TextAdventureGame) ProcessAction(action string) (string, error) {
	ctx := context.Background()

	// 添加玩家行动到消息历史
	g.messages = append(g.messages, model.UserMessage(action))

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
