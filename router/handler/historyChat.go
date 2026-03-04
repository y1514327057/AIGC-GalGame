package handler

import (
	"AICHAT/character"
	"AICHAT/model"
	"AICHAT/rustcgo/bridge"
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

const limit = 20

func GetHistoryChat(c *gin.Context) {
	var req model.MemoryLoading
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
		return
	}
	char, ok := character.Characters[req.AiId]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "角色不存在"})
		return
	}
	searchTime := req.BeforeTime
	if searchTime == 0 {
		searchTime = time.Now().Unix() + 10000
	}
	//先从冷数据加载
	var hasmore bool = false
	memoryPath := fmt.Sprintf("character/%d/%d-memory-%s.json", char.ID, char.ID, req.Type)
	activeBytes, err := os.ReadFile(memoryPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "读取文件路径失败:" + memoryPath,
		})
		return
	}
	var activeMsgs []model.MemoryMessage
	if err := json.Unmarshal(activeBytes, &activeMsgs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "解析文件失败:" + memoryPath,
		})
		return
	}
	var activeOldestTime = int64(0)
	if len(activeMsgs) > 0 {
		activeOldestTime = activeMsgs[0].TimeStamp
	}
	var filtered []model.MemoryMessage
	//如果比热记忆还要早
	coldpath := fmt.Sprintf("fullmemory/%d/%d-full.bin", char.ID, char.ID)
	if searchTime <= activeOldestTime || len(activeMsgs) == 0 {
		//RUST调用读取
		coldMemory, err := bridge.LoadHistory(coldpath, searchTime, 20)
		if err != nil {
			log.Printf("Rust 读取冷记忆失败: %v", err)
		}
		filtered = coldMemory
		hasmore = len(filtered) >= limit
		//GO端实现的
		//filtered, hasmore = ReadFromColdMemory(char.ID, req.Type, searchTime, limit)
	} else {
		//先从热数据找
		for i := len(activeMsgs) - 1; i >= 0; i-- {
			if activeMsgs[i].TimeStamp >= searchTime {
				continue
			}
			filtered = append(filtered, activeMsgs[i])
			if len(filtered) >= limit {
				hasmore = true
				break
			}
		}
		//不够从冷记忆找
		//TODO Rust重写
		if len(filtered) < limit {
			//coldMsgs, moreMsg := ReadFromColdMemory(char.ID, req.Type, activeOldestTime, limit-len(filtered))
			//filtered = append(filtered, coldMsgs...)
			//hasmore = moreMsg
			needed := limit - len(filtered)
			coldMemory, err := bridge.LoadHistory(coldpath, activeOldestTime, needed)
			if err == nil {
				filtered = append(filtered, coldMemory...)
				hasmore = len(coldMemory) >= needed
			}
		}
	}
	// 3. 统一反转顺序并返回
	for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
		filtered[i], filtered[j] = filtered[j], filtered[i]
	}
	c.JSON(http.StatusOK, gin.H{
		"data":     filtered,
		"has_more": hasmore,
	})
}
func ReadFromColdMemory(charId int, chatType string, searchTime int64, limit int) ([]model.MemoryMessage, bool) {
	var result []model.MemoryMessage
	cursorTime := time.Unix(searchTime, 0)
	for i := 0; i < 6; i++ {
		//当前的月份
		monthStr := cursorTime.Format("2006-01")
		path := fmt.Sprintf("./fullmemory/%d/%s-%s.jsonl", charId, monthStr, chatType)
		file, err := os.Open(path)
		if err != nil {
			// 文件不存在（这个月没聊天），跳过找上个月
			cursorTime = cursorTime.AddDate(0, -1, 0)
			continue
		}
		//存储这个月的数据
		var monthMsgs []model.MemoryMessage
		//逐行读取
		//开了一个最大64KB的内存
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var m model.MemoryMessage
			if err := json.Unmarshal(scanner.Bytes(), &m); err == nil {
				// 只取在搜索时间之前的
				if m.TimeStamp < searchTime {
					monthMsgs = append(monthMsgs, m)
				}
			}
		}
		file.Close()
		for j := len(monthMsgs) - 1; j >= 0; j-- {
			result = append(result, monthMsgs[j])
			if len(result) >= limit {
				return result, true
			}
		}
		cursorTime = cursorTime.AddDate(0, -1, 0)
	}
	return result, false
}
