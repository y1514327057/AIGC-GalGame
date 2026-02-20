package llm

import (
	"AICHAT/character"
	"AICHAT/config"
	"AICHAT/model"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/sashabaranov/go-openai"
)

var (
	SystemFormat string
	apiClient    *openai.Client
	once         sync.Once
)

func InitSystemFormat() error {
	path := "llm/prompt_systemformat.txt"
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

func GetChatResponse(ctx context.Context, req model.WSRequest) (model.WSResponse, error) {
	cfg := config.Cfg.LLM
	client := getClient()
	charID := req.AiId
	userMsg := req.Content
	chatType := req.Type //story || one2one
	char, ok := character.Characters[charID]
	if !ok {
		return model.WSResponse{}, fmt.Errorf("character %d not found", charID)
	}
	//读取记忆
	var memory []model.MemoryMessage
	//解析记忆
	//character/xiubi/xiubi-memory-one2one
	memoryPath := fmt.Sprintf("character/%s/%s-memory-%s.json", char.FileName, char.FileName, req.Type)
	memoryByte, err := os.ReadFile(memoryPath)
	if err == nil && len(memoryByte) > 0 {
		err := json.Unmarshal(memoryByte, &memory)
		if err != nil {
			return model.WSResponse{}, fmt.Errorf("unmarshal Memory Failed:%d", charID)
		}
	}
	// fmt.Printf("memory Path:%v", memoryPath)
	// fmt.Printf("memory Length:%v", len(memoryByte))
	// fmt.Printf("memory:%v", string(memoryByte))
	//读取状态
	//character/xiubi/xiubi-state-one2one
	statePath := fmt.Sprintf("character/%s/%s-state-%s.json", char.FileName, char.FileName, req.Type)
	var currentState model.CurrentState
	stateByte, err := os.ReadFile(statePath)
	if err == nil && len(stateByte) > 0 {
		if err := json.Unmarshal(stateByte, &currentState); err != nil {
			return model.WSResponse{}, fmt.Errorf("unmarshal State Failed:%d", charID)
		}
	} else {
		//用默认状态
		currentState = model.DefaultState(char.UserName)
	}
	// fmt.Printf("state Path:%v", statePath)
	// fmt.Printf("state Length:%v", len(stateByte))
	// fmt.Printf("state:%v", string(stateByte))
	statePrompt := BuildStatePrompt(currentState)
	//构造Message
	messages := []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: char.PersonaContent}, // 性格
	}
	//构建LLM可识别的聊天记录
	for _, m := range memory {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: statePrompt,
	})
	messages = append(messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleSystem, Content: SystemFormat,
	})
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: userMsg,
	})
	//当前系统时间
	timePrompt := BuildTimePrompt()
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: timePrompt,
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
		return model.WSResponse{}, err
	}
	//更新记忆
	//更新状态
	//这里aiContent就是string类型
	aiContent := resp.Choices[0].Message.Content
	if err := UpdateMemoryAndState(charID, userMsg, aiContent, chatType); err != nil {
		fmt.Printf("警告: 数据更新失败: %v\n", err)
	}
	//构建WSResponse
	wsResp := model.WSResponse{
		UserId:  0,
		AiId:    charID,
		Content: aiContent,
	}
	return wsResp, nil
}

func UpdateMemoryAndState(charID int, userMsg string, aiRawMsg string, chatType string) error {
	start := strings.Index(aiRawMsg, "{")
	end := strings.LastIndex(aiRawMsg, "}")
	if start == -1 || end == -1 {
		return fmt.Errorf("未找到有效 JSON")
	}
	cleanJSON := aiRawMsg[start : end+1]
	fixedJSON := strings.ReplaceAll(cleanJSON, `\`, `\\`)
	fixedJSON = strings.ReplaceAll(fixedJSON, `\\`, `\`)
	//State
	char := character.Characters[charID]
	var aiResp model.DeepSeekResponse
	if err := json.Unmarshal([]byte(fixedJSON), &aiResp); err != nil {
		return fmt.Errorf("解析AI JSON失败: %v", err)
	}
	statePath := fmt.Sprintf("character/%s/%s-state-%s.json", char.FileName, char.FileName, chatType)
	var currentState model.CurrentState
	stateByte, _ := os.ReadFile(statePath)
	if err := json.Unmarshal(stateByte, &currentState); err != nil {
		return fmt.Errorf("解析状态失败:%v", err)
	}
	//更新状态
	currentState.Physical.Emotion = aiResp.Emotion
	currentState.Physical.Outfit = aiResp.Outfit
	currentState.Physical.Pose = aiResp.Pose
	currentState.Physical.Body = aiResp.Body
	currentState.Runtime.CurTime = aiResp.Time
	//更新写回文件
	newStateByte, err := json.MarshalIndent(currentState, "", " ")
	if err != nil {
		return fmt.Errorf("写回文件失败:%v", err)
	}
	//4R 2W 1X
	if err := os.WriteFile(statePath, newStateByte, 0644); err != nil {
		return fmt.Errorf("写回状态失败:%v", err)
	}
	//----------------------------
	//Memory
	memoryPath := fmt.Sprintf("character/%s/%s-memory-%s.json", char.FileName, char.FileName, chatType)
	var memory []model.MemoryMessage
	memoryByte, err := os.ReadFile(memoryPath)
	if err != nil {
		return fmt.Errorf("读取文件失败")
	}
	if len(memoryByte) > 0 {
		if err := json.Unmarshal(memoryByte, &memory); err != nil {
			return fmt.Errorf("解析记忆失败:%v", err)
		}
	}
	//存入user内容
	now := time.Now().Unix()
	memory = append(memory, model.MemoryMessage{
		Role:      openai.ChatMessageRoleUser,
		Content:   userMsg,
		Type:      chatType,
		TimeStamp: now,
	})
	//存储assistant内容
	memory = append(memory, model.MemoryMessage{
		Role:      openai.ChatMessageRoleAssistant,
		Content:   aiResp.Text,
		Type:      chatType,
		TimeStamp: now + 1,
	})
	//本地存50--->不够再放向量库
	if len(memory) > 50 {
		//TODO 压缩--->存储
		//踢出之前
		//做向量化存储
		memory = memory[len(memory)-50:]
	}
	newMemoryByte, err := json.MarshalIndent(memory, "", "  ")
	if err := os.WriteFile(memoryPath, newMemoryByte, 0644); err != nil {
		return fmt.Errorf("写入记忆失败:%v", err)
	}
	return nil
}
