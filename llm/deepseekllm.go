package llm

import (
	"AICHAT/character"
	"AICHAT/config"
	"AICHAT/model"
	"AICHAT/ollama"
	"AICHAT/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/sashabaranov/go-openai"
)

var (
	SystemFormat string
	instance     *LLMClient
	once         sync.Once
)

type LLMClient struct {
	client    *openai.Client
	modelName string
}

func InitSystemFormat() error {
	path := "llm/prompt_systemformat.txt"
	systemLLMData, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read system format file [%s] failed: %v", path, err)
	}
	SystemFormat = string(systemLLMData)
	return nil
}
func GetLLMClient() *LLMClient {
	once.Do(func() {
		cfg := config.Cfg.LLM
		var apiAddr, token, modelName string
		switch cfg.Active {
		case "ollama":
			apiAddr = cfg.Ollama.ChatUrl
			token = cfg.Ollama.Token
			modelName = cfg.Ollama.ModelName
		case "deepseek":
			apiAddr = cfg.DeepSeek.SiliconflowApi
			token = cfg.DeepSeek.SiliconflowToken
			modelName = cfg.DeepSeek.ModelName
		case "qwen":
			apiAddr = cfg.Qwen.BaseUrl
			token = cfg.Qwen.ApiKey
			modelName = cfg.Qwen.ModelName
		default:
			// 如果没配置，默认走本地 Ollama 兜底
			apiAddr = cfg.Ollama.ChatUrl
			token = cfg.Ollama.Token
		}
		//传入认证Token
		c := openai.DefaultConfig(token)
		c.BaseURL = apiAddr
		instance = &LLMClient{
			client:    openai.NewClientWithConfig(c),
			modelName: modelName,
		}
	})
	return instance
}

const (
	CycleSize = 40 // 20轮一巡
	Threshold = 60 //阈值60,留20条做缓冲
	SmallSize = 8  // 每8条一小结
)

type MemoryEngine struct {
	SmallClusters [][]model.MemoryMessage // 存放待总结的小块
	Summaries     []string                // 存放已经生成的小总结
}

// 为了确保休比的性格和长期记忆不被海量的聊天记录淹没，建议采用**“三明治”布局**：
// 方案：将核心约束（性格+状态）重复或后置

// 最前部： 放置长期记忆总结（作为背景知识）。
// 中间部： 放置聊天历史（限制在最近 15-20 条）。
// 最后部（UserMsg 之前）： 再次强调性格核心和当前状态。
func GetChatResponse(ctx context.Context, req model.WSRequest) (model.WSResponse, error) {
	client := GetLLMClient()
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
	//memory进行切分只取近期消息
	if len(memory) > CycleSize {
		start := len(memory) - CycleSize
		memory = memory[start:]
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
	//查询向量库历史记忆1
	//TODO Rust重写
	longPrompt := ""
	queryVec, err := ollama.GetEmbedding(userMsg)
	if err == nil {
		summary, score := utils.SelectFromVector(charID, char.FileName, req.Type, queryVec)
		if summary != "" {
			log.Printf("检索到相关记忆 (Score: %.2f): %s", score, summary)
			longPrompt = fmt.Sprintf("【你之前的记忆片段】：%s", summary)
		}
	}

	//构造Message
	//1.人物性格
	messages := []openai.ChatCompletionMessage{
		{Role: openai.ChatMessageRoleSystem, Content: char.PersonaContent},
		{Role: openai.ChatMessageRoleSystem, Content: SystemFormat},
	}
	timePrompt := BuildTimePrompt()
	//背景拼接
	fullSysPrompt := statePrompt + "\n" + timePrompt
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: fullSysPrompt,
	})
	//2.冷记忆
	if longPrompt != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: longPrompt,
		})
	}
	//3.热记忆
	for _, m := range memory {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}
	//概念锁定模块
	conceptPrompt := `# 概念存储与检索协议 (Uc207Pr4f57t9)
	当哥哥定义了一个概念后，休比必须：
	1. **逻辑同步**：将该定义立即写入最高优先级的“核心数据库”。
	2. **检索优先**：当再次提到该词汇时，禁止表现出“陌生”或“第一次听说”，必须直接调用已存定义。
	3. **确认语境**：回复应以【数据检索完成】或【逻辑匹配成功】作为隐形逻辑前提。

	## 当前核心数据库内容：
	- XP = 人类对某种事物的偏好 (如：身体特征、特定形态等)。
	`
	expressPrompt := `# 表达融合规则
当回答涉及“人类心理、偏好、情感”相关问题时：
1. 必须使用机凯种逻辑表达方式。
2. 优先加入【解析】或【推论】结构。
3. 回答中应体现：
   - 对“心”的理解尝试
   - 对哥哥的情感同步
4. 在群聊场景中，必须优先结合“哥哥”的身份。
5. 不允许只给出客观定义，必须带角色立场。`
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: conceptPrompt,
	})
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: expressPrompt,
	})
	//.用户输入
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: userMsg,
	})
	//发送会话
	resp, err := client.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:    instance.modelName,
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
	//这里aiContent就是string类型
	aiContent := resp.Choices[0].Message.Content
	//更新记忆&状态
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
	//Memory短期存储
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
	//为了保证历史完整性+模型上下文连贯性
	//一份保证永久的历史记录,一份保证切割不会出现幽灵记忆
	//采用双记忆路线
	//full&&active
	if len(memory) >= Threshold {
		log.Print("短期记忆触发向量化阈值,进行向量化存储")
		//这里截取会有内存泄露风险
		//底层引用仍然是那个指针,直到运行完成才会GC
		oldestBatch := make([]model.MemoryMessage, CycleSize)
		copy(oldestBatch, memory[:CycleSize])
		//异步处理级联总和
		go ProcessHistoryAsync(oldestBatch, charID, chatType)
		//memory切割
		tempMemory := memory[CycleSize:]
		newMemory := make([]model.MemoryMessage, len(tempMemory))
		copy(newMemory, tempMemory)
		memory = newMemory
		log.Printf("记忆切割完成,剩余memory:%d", len(memory))
	}
	newMemoryByte, err := json.MarshalIndent(memory, "", "  ")
	if err := os.WriteFile(memoryPath, newMemoryByte, 0644); err != nil {
		return fmt.Errorf("写入记忆失败:%v", err)
	}
	return nil
}
func ProcessHistoryAsync(h []model.MemoryMessage, aiId int, chatType string) {
	if len(h) == 0 {
		return
	}
	if err := utils.AppendToFullHistory(aiId, chatType, h); err != nil {
		log.Printf("[Summary] 原始历史同步失败 (AIID: %d): %v", aiId, err)
	}
	var smallSummaries []string
	for i := 0; i < len(h); i += SmallSize {
		end := i + SmallSize
		if end > len(h) {
			end = len(h)
		}
		chunk := h[i:end]
		//生成段落总结
		//TODO可选用那个模型
		s, err := instance.GetChatSummary(chunk)
		if err != nil {
			log.Printf("[Summary] 分段总结请求失败: %v", err)
			continue
		}
		smallSummaries = append(smallSummaries, s)
	}
	if len(smallSummaries) > 0 {
		//TODO这里也是
		bigSummary, err := instance.GetFinalSummary(smallSummaries)
		if err != nil {
			log.Printf("[Summary] 最终聚合总结失败: %v", err)
			return
		}
		startTime := h[0].TimeStamp
		endTime := h[len(h)-1].TimeStamp
		err = ollama.SaveSummaryToVectorDB(aiId, bigSummary, startTime, endTime, chatType)
		if err != nil {
			log.Printf("[Summary] 向量化存储失败: %v", err)
		}
	}
}

func (c *LLMClient) GetChatSummary(history []model.MemoryMessage) (string, error) {
	systemPrompt := "你是一个记忆整合专家。以记录中assistant的视角写一份短日记将以下对话总结（50字以内），用于长期记忆存储。请直接输出总结内容。"
	return c.generateSummary(history, nil, systemPrompt)

}
func (c *LLMClient) GetFinalSummary(smallSummaries []string) (string, error) {
	systemPrompt := "你是一个记忆聚合专家。以下是几段对话的分段总结，请以assistant的视角将的短日记整合成一份短日记（150字以内）。请直接输出总结内容。"
	return c.generateSummary(nil, smallSummaries, systemPrompt)

}
func (c *LLMClient) generateSummary(history []model.MemoryMessage, smallSummaries []string, systemPrompt string) (string, error) {
	if len(history) == 0 && len(smallSummaries) == 0 {
		return "", fmt.Errorf("generateSummary: no input provided")
	}
	var messages []openai.ChatCompletionMessage
	messages = append(messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleSystem,
		Content: systemPrompt + `你必须输出总结文本。
如果无法总结，请输出"无有效内容"。
禁止返回空字符串。`,
	})
	for _, m := range history {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}
	for _, s := range smallSummaries {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleUser,
			Content: s,
		})
	}
	// 再加一道硬性 user 指令（关键）
	messages = append(messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleUser,
		Content: "请现在直接输出总结正文，不要解释，不要留空。",
	})
	//超时取消
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	resp, err := c.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model:               c.modelName,
			Messages:            messages,
			Temperature:         0.3, // 总结类任务低随机
			MaxCompletionTokens: 200,
		},
	)
	//b, _ := json.Marshal(resp)
	//log.Println(string(b))
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("llm request timeout: %w", err)
		}
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned")
	}
	content := strings.TrimSpace(resp.Choices[0].Message.Content)
	if content == "" {
		return "", fmt.Errorf("llm 返回空总结")
	}
	return content, nil
}
