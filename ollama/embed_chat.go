package ollama

import (
	"AICHAT/config"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// nomic-embed-text 768维度

type EmbeddingResponse struct {
	Embedding []float32 `json:"embedding"`
}

const (
	ModelEmbedding = "nomic-embed-text"
)

func GetEmbedding(text string) ([]float32, error) {
	url := config.Cfg.LLM.Ollama.BaseUrl
	//拼接向量URL
	embeddingUrl := url + "/api/embeddings"
	payload := map[string]string{
		"model":  ModelEmbedding,
		"prompt": text,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("转二进制失败:%v", err)
	}
	//发送POST请求
	resp, err := http.Post(embeddingUrl, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, fmt.Errorf("调用Ollama向量接口失败: %v", err)
	}
	//关闭TCP连接,数据流
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama返回错误状态码: %d", resp.StatusCode)
	}
	var result EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析向量响应失败: %v", err)
	}
	return result.Embedding, nil
}
