package handler

import (
	"AICHAT/character"
	"AICHAT/model"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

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
	//定位文件路径
	memoryPath := fmt.Sprintf("character/%s/%s-memory-%s.json", char.FileName, char.FileName, req.Type)
	var historyMessages []model.MemoryMessage
	memoryBytes, err := os.ReadFile(memoryPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "读取文件路径失败:" + memoryPath,
		})
		return
	}
	if err := json.Unmarshal(memoryBytes, &historyMessages); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unmarshal memoryBytes Failed",
		})
		return
	}
	if len(historyMessages) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"data":     []model.MemoryMessage{},
			"has_more": false,
		})
		return
	}
	//排序--->取最新的20条信息,如果BeforeTime==0
	searchTime := req.BeforeTime
	if searchTime == 0 {
		searchTime = time.Now().Unix() + 10000 //做缓冲,消息不可能从未来发送
	}
	//倒序找
	var filtered []model.MemoryMessage
	for i := len(historyMessages) - 1; i >= 0; i-- {
		if historyMessages[i].TimeStamp < searchTime {
			filtered = append(filtered, historyMessages[i])
		}
		if len(filtered) >= 20 {
			break
		}
	}
	//消息格式 最新->较新->旧
	//反转
	for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
		filtered[i], filtered[j] = filtered[j], filtered[i]
	}
	//返回Data
	c.JSON(http.StatusOK, gin.H{
		"data": filtered,
		//判断是否还有多余的
		"has_more": len(filtered) > 0 && filtered[0].TimeStamp > historyMessages[0].TimeStamp,
	})
}
