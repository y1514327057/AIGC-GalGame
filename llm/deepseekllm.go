package llm

import (
	"AICHAT/character"
	"AICHAT/config"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/sashabaranov/go-openai"
)

var (
	SystemFormat string
	apiClient    *openai.Client
	once         sync.Once
)

func InitSystemFormat() error {
	path := "llm/prompt_systemformat"
	systemLLMData, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read system format file [%s] failed: %v", path, err)
	}
	SystemFormat = string(systemLLMData)
	return nil
}

// 单例化
func getClient() *openai.Client {
	once.Do(func() {
		cfg := config.Cfg.LLM
		c := openai.DefaultConfig(cfg.SiliconflowToken)
		c.BaseURL = cfg.SiliconflowApi
		apiClient = openai.NewClientWithConfig(c)
	})
	return apiClient
}

func GetChatResponse(ctx context.Context, charID int, userMsg string) (string, error) {
	cfg := config.Cfg.LLM
	client := getClient()
	//读取记忆
	var memory []openai.ChatCompletionMessage
	char, ok := character.Characters[charID]
	if !ok {
		return "", fmt.Errorf("character %d not found", charID)
	}
	//解析记忆
	memoryByte, err := os.ReadFile(char.Memory)
	if err == nil && len(memoryByte) > 0 {
		err := json.Unmarshal(memoryByte, &memory)
		if err != nil {
			return "", fmt.Errorf("Unmarshal Memory Failed:%d", charID)
		}
	}
	//构造Message
	messages := []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: char.PersonaContent}, // 关键：使用内存里的性格
		{Role: openai.ChatMessageRoleSystem, Content: SystemFormat},        // 你要求的 JSON 格式
	}
	messages = append(messages, memory...)
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: userMsg,
	})
	resp, err := client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    cfg.ModelName,
			Messages: messages,
			Stream:   false,
			ResponseFormat: &openai.ChatCompletionResponseFormat{
				Type: openai.ChatCompletionResponseFormatTypeJSONObject,
			},
		},
	)
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content, nil
}
