package ollama

import (
	"AICHAT/character"
	"AICHAT/model"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

// 15轮对话为一轮
func SaveSummaryToVectorDB(aiId int, summaryText string, startTime int64, endTime int64, chatType string) error {
	var vm model.VectorMemory
	vm.AiId = aiId
	vm.StartTime = startTime
	vm.EndTime = endTime
	vm.FileName = character.Characters[aiId].FileName
	vm.Type = chatType
	vm.Summary = summaryText
	vector, err := GetEmbedding(summaryText)
	if err != nil {
		return fmt.Errorf("生成向量失败: %v", err)
	}
	if len(vector) == 0 {
		return fmt.Errorf("生成向量失败: 空向量, summaryText长度=%d 内容=%q",
			len(summaryText), summaryText)
	}
	vm.Vector = vector
	//保存到向量库||本地
	if err = saveToLocal(vm); err != nil {
		return fmt.Errorf("向量化保存失败:%v", err)
	}
	return nil
}
func saveToLocal(vm model.VectorMemory) error {
	baseDir := "./vectorDB"
	subDir := fmt.Sprintf("%s/%d-%s", baseDir, vm.AiId, vm.FileName)
	if err := os.MkdirAll(subDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}
	//10001-xiubi/vector-one2one.jsonl
	filePath := fmt.Sprintf("%s/vector-%s.jsonl", subDir, vm.Type)
	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开文件失败: %v", err)
	}
	defer f.Close()
	jsonData, err := json.Marshal(vm)
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}
	n, err := f.WriteString(string(jsonData) + "\n")
	if err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}
	log.Printf(" [Memory] AiId:%d 记忆存储成功, 写入 %d 字节", vm.AiId, n)
	return nil
}
