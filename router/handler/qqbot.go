package handler

import (
	"AICHAT/llm"
	"AICHAT/model"
	"AICHAT/qqbot"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type BotResp struct {
	Text string `json:"text"`
}

func HandleQQMessage(c *gin.Context) {
	var event qqbot.QQEvent
	if err := c.ShouldBindJSON(&event); err != nil {
		return
	}
	//只过滤群聊消息
	//机器人的ID
	selfIdStr := "3784189174"
	if event.MessageType == "group" && event.PostType == "message" {
		//检查机器人是否被@了
		isAtMe := false
		cleanText := ""
		for _, m := range event.Message {
			if m.Type == "at" && m.Data["qq"] == selfIdStr {
				isAtMe = true
			} else {
				cleanText += m.Data["text"]
			}
		}
		if isAtMe {
			cleanText = strings.TrimSpace(cleanText)
			fmt.Printf("【群聊指令】群:%v 用户:%s 内容:%s\n", event.GroupId, event.Sender.Nickname, cleanText)
			//相当于是在ws中发送了一个消息
			//构建WS请求
			go func(gid int64, uid int64, text string, nickname string) {
				// 1. 定义开发者 QQ
				const DeveloperQQ = 1514327057
				// 2. 注入身份标签 (这是关键！)
				var identityText string
				if uid == DeveloperQQ {
					// 匹配提示词：当前对话者是【哥哥】
					identityText = fmt.Sprintf("【身份：哥哥】%s", text)
				} else {
					// 匹配提示词：面对其他普通群友，保持高冷
					identityText = fmt.Sprintf("【身份：普通群友(%s)】%s", nickname, text)
				}
				req := model.WSRequest{
					UserId:  int(uid),
					AiId:    10001,
					Content: identityText,
					Type:    "group",
				}
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()
				resp, err := llm.GetChatResponse(ctx, req, SendChan)
				if err != nil {
					fmt.Println("LLM调用失败:", err)
					return
				}
				var result BotResp
				err = json.Unmarshal([]byte(resp.Content), &result)
				if err != nil {
					// 💡 保底逻辑：如果解析失败，说明 AI 可能没按 JSON 格式出牌，直接发原始内容
					log.Printf("解析 JSON 失败，直接发送原文: %v", err)
					sendToNapCat(gid, uid, resp.Content)
					return
				}
				sendToNapCat(gid, uid, result.Text)
			}(event.GroupId, event.UserId, cleanText, event.Sender.Nickname)
		}
		c.JSON(200, gin.H{"status": "ok"})
	}
}
func sendToNapCat(groupId int64, uid int64, text string) {
	token := "K0gf~gT.-93iWIdH"
	url := fmt.Sprintf("http://127.0.0.1:8081/send_group_msg?access_token=%s", token)
	reply := fmt.Sprintf("[CQ:at,qq=%d] %s", uid, text)
	payload := map[string]interface{}{
		"group_id": groupId,
		"message":  reply,
	}
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		log.Print("解析QQpayload失败")
		return
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBytes))
	if err != nil {
		log.Printf("向 NapCat 发送消息失败: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		log.Printf("[SUCCESS] 已成功回传给群 %d 的哥哥", groupId) // log 会自动带上时间戳
	} else {
		// 读取一下 Body 可能会告诉你为什么失败（比如禁言或频率限制）
		log.Printf("[ERROR] NapCat 拒绝了回复请求! 状态码: %d", resp.StatusCode)
	}
}
