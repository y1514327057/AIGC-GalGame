package ollama

import (
	"AICHAT/config"
	"AICHAT/model"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	ModelChat = "gemma3:4b"
)

func GetLocalChatSummary(history []model.MemoryMessage) (string, error) {
	//发送请求到LLM
	var oMsgs []map[string]string
	oMsgs = append(oMsgs, map[string]string{
		"role":    "system",
		"content": "你是一个记忆整理专家。请将以下对话总结为一段简短、客观的陈述（50字以内），用于长期记忆存储。请直接输出总结内容。",
	})
	for _, m := range history {
		oMsgs = append(oMsgs, map[string]string{
			"role":    m.Role,
			"content": m.Content,
		})
	}
	//准备总结接口
	chatUrl := config.Cfg.Ollama.Url + "/api/chat"
	payload := map[string]interface{}{
		"model":    "gemma3:4b",
		"messages": oMsgs,
		"stream":   false,
	}
	jsonPayload, err := json.Marshal(payload)
	resp, err := http.Post(chatUrl, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", fmt.Errorf("总结请求失败: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama 返回错误状态码: %d", resp.StatusCode)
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
	if !result.Done {
		return "", fmt.Errorf("AI 未能完成总结任务")
	}
	return result.Message.Content, nil
}
