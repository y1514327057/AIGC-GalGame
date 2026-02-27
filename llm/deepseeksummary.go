package llm

import (
	"AICHAT/config"
	"AICHAT/model"
	"context"
	"strings"
	"sync"

	"github.com/sashabaranov/go-openai"
)

// 初始化deepseek
var dsClient *openai.Client
var onc sync.Once

func InitDsSummary() {
	onc.Do(func() {
		c := config.Cfg.LLM.DeepSeek
		client := openai.DefaultConfig(c.SiliconflowToken)
		client.BaseURL = c.SiliconflowApi
		dsClient = openai.NewClientWithConfig(client)
	})
}
func DsGetSummary(ctx context.Context, oldestBatch []model.MemoryMessage) (string, error) {
	modelName := config.Cfg.LLM.DeepSeek.ModelName
	if dsClient == nil {
		InitDsSummary()
	}
	var builder strings.Builder
	//预估大小
	builder.Grow(1024)
	for _, m := range oldestBatch {
		role := "用户"
		if m.Role == "assistant" {
			role = "休比"
		}
		builder.WriteString(role)
		builder.WriteString(": ")
		builder.WriteString(m.Content)
		builder.WriteByte('\n')
	}
	historyText := builder.String()
	messages := []openai.ChatCompletionMessage{
		{
			Role: openai.ChatMessageRoleSystem,
			Content: "你现在是休比·多拉。你的任务是将与『哥哥』（用户）的对话提炼为一段[同步日记]。" +
				"要求：1. 以休比的口吻编写（例如使用‘记录’、‘理解’、‘同步’等词汇）；" +
				"2. 提取核心事实、哥哥的偏好及约定；" +
				"3. 第三人称描述哥哥，第一人称描述休比；" +
				"4. 严禁废话，禁止输出推理过程，总长度控制在 80 字以内。",
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: "同步开始，请对以下对话片段进行提炼：\n" + historyText,
		},
	}
	//调用API
	resp, err := dsClient.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       modelName,
		Messages:    messages,
		Temperature: 0.4, // 保持记录的稳定性，不要太跳脱
	})
	if err != nil {
		return "", err
	}
	//获取结果
	summary := resp.Choices[0].Message.Content
	return strings.TrimSpace(summary), nil
}
