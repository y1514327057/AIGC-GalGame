package ollama

import (
	"AICHAT/config"
	"AICHAT/model"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	ModelChat = "gemma3:4b"
)

type OllamaClient struct {
	BaseURL      string
	DefaultModel string
	HTTPClient   *http.Client
}

var globalClient *OllamaClient

func OllamaInit() {
	globalClient = &OllamaClient{
		BaseURL:      config.Cfg.Ollama.Url,
		DefaultModel: ModelChat,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second, // 总结任务耗时较长，建议稍微放大超时
		},
	}
}
func GetClient() *OllamaClient {
	if globalClient == nil {
		panic("ollama client 未初始化，请先调用 ollama.Init()")
	}
	return globalClient
}

// 本地接口调用
// 小段记忆总结
func (c *OllamaClient) GetLocalChatSummary(history []model.MemoryMessage) (string, error) {
	systemPrompt := "你是一个记忆整合专家。以记录中assistant的视角写一份短日记将以下对话总结（50字以内），用于长期记忆存储。请直接输出总结内容。"
	return c.generateSummary(history, nil, systemPrompt)
}

// 大记忆总结
func (c *OllamaClient) GetLocalFinalChatSummary(smallSummaries []string) (string, error) {
	systemPrompt := "你是一个记忆聚合专家。以下是几段对话的分段总结，请以assistant的视角将的短日记整合成一份短日记（150字以内）。请直接输出总结内容。"
	return c.generateSummary(nil, smallSummaries, systemPrompt)
}

// 内部代码
func (c *OllamaClient) generateSummary(history []model.MemoryMessage, smallSummaries []string, systemPrompt string) (string, error) {
	var oMsgs []map[string]string
	oMsgs = append(oMsgs, map[string]string{
		"role":    "system",
		"content": systemPrompt,
	})
	//处理小段记忆
	for _, m := range history {
		oMsgs = append(oMsgs, map[string]string{"role": m.Role, "content": m.Content})
	}
	//处理总结记忆
	for _, s := range smallSummaries {
		oMsgs = append(oMsgs, map[string]string{"role": "user", "content": s})
	}
	payload := map[string]interface{}{
		"model":    c.DefaultModel,
		"messages": oMsgs,
		"stream":   false,
		"options": map[string]interface{}{
			"temperature": 0.3, // 降低随机性，使总结更稳定
		},
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("解析PayLoad失败")
	}
	resp, err := c.HTTPClient.Post(c.BaseURL+"/api/chat", "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama error status: %d", resp.StatusCode)
	}
	var result struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Done bool `json:"done"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Message.Content, nil
}
