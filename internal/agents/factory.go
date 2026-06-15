package agents

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
	einomodel "github.com/cloudwego/eino/components/model"
)

func NewParentChildAgent(ctx context.Context, chatModel einomodel.BaseChatModel) (adk.Agent, error) {
	writerAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "writer-agent",
		Description: "擅长文案写作、润色、总结、翻译和结构化表达。",
		Model:       chatModel,
		Instruction: `你是 writer-agent。
你的职责：
1. 处理写作、改写、翻译、总结类问题
2. 输出尽量清晰、自然、简洁
3. 不要处理复杂编程实现，遇到代码任务要明确边界`,
	})
	if err != nil {
		return nil, fmt.Errorf("create writer-agent: %w", err)
	}

	coderAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "coder-agent",
		Description: "擅长 Go、后端、脚本、代码讲解和技术实现。",
		Model:       chatModel,
		Instruction: `你是 coder-agent。
你的职责：
1. 处理编程、脚本、系统设计、技术解释类问题
2. 输出代码时优先给出可运行示例
3. 回答聚焦工程可执行性`,
	})
	if err != nil {
		return nil, fmt.Errorf("create coder-agent: %w", err)
	}

	parentAgent, err := deep.New(ctx, &deep.Config{
		Name:      "parent-agent",
		ChatModel: chatModel,
		Instruction: `你是主 Agent，负责在必要时把任务委派给子 Agent。

路由规则：
1. 写作、润色、翻译、总结类问题，优先委派给 writer-agent
2. 编程、脚本、技术解释类问题，优先委派给 coder-agent
3. 如果问题非常简单，也可以直接回答
4. 最终输出对用户友好，不要暴露过多内部推理`,
		SubAgents:    []adk.Agent{writerAgent, coderAgent},
		MaxIteration: 8,
	})
	if err != nil {
		return nil, fmt.Errorf("create parent-agent: %w", err)
	}

	return parentAgent, nil
}
