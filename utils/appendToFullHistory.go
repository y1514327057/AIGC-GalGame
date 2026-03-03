package utils

import (
	"AICHAT/character"
	"AICHAT/model"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

var historyMu sync.Mutex

// 角色文件夹+日期分片
func AppendToFullHistory(aiId int, chatType string, history []model.MemoryMessage) error {
	if len(history) == 0 {
		log.Printf("No History Need to Persist")
		return nil
	}
	//进行时间分片处理
	currentMonth := time.Now().Format("2006-01")
	//先准备好数据
	var payload []byte
	for _, m := range history {
		data, err := json.Marshal(m)
		if err != nil {
			log.Printf("解析失败%v", err)
			continue
		}
		payload = append(payload, data...)
		payload = append(payload, '\n')
	}
	if len(payload) == 0 {
		return nil
	}
	//拼接路径
	char := character.Characters[aiId]
	//fullmemory/10001/26-02-one2one.json
	// 替代 fmt.Sprintf
	fileName := fmt.Sprintf("%s-%s.jsonl", currentMonth, chatType)
	charIdstr := strconv.Itoa(char.ID)
	path := filepath.Join("fullmemory", charIdstr, fileName)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("无法创建目录 [%s]: %v", dir, err)
	}
	historyMu.Lock()
	defer historyMu.Unlock()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("无法打开或创建历史文件: %v", err)
	}
	defer f.Close()
	_, err = f.Write(payload)
	if err != nil {
		return fmt.Errorf("write failed: %v", err)
	}
	//log.Printf("写入文件成功,共%d个字节", n)
	return nil
}
