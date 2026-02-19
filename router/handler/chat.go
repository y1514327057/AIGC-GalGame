package handler

import (
	"AICHAT/llm"
	"AICHAT/model"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	//允许所有跨域请求
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWebSocket(c *gin.Context) {
	//进行连接升级
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to upgrade websocket",
		})
		return
	}
	defer conn.Close()

	for {
		//读取消息
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("ReadMessage error:", err)
			break
		}

		var req model.WSRequest
		if err := json.Unmarshal(message, &req); err != nil {
			log.Printf("Unmarshal Json Content Failed:%v", err)
			continue
		}

		//LLM处理消息
		//通过一个作用域确保cancel立即执行
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		resp, err := llm.GetChatResponse(ctx, req.AiId, req.Content)
		cancel()
		if err != nil {
			errResp := model.WSResponse{
				UserId: req.UserId,
				AiId:   req.AiId,
				Error:  err.Error(),
			}
			bytes, err := json.Marshal(errResp)
			if err != nil {
				log.Panicf("Marshal errResp Failed")
				return
			}
			if err = conn.WriteMessage(websocket.TextMessage, bytes); err != nil {
				log.Printf("WriteMessage errResponse Failed")
				return
			}
			continue
		}
		response := model.WSResponse{
			UserId:  resp.UserId,
			AiId:    resp.AiId,
			Content: resp.Content,
		}
		bytes, err := json.Marshal(response)
		if err != nil {
			log.Println("Marshal response error:", err)
			continue
		}
		if err := conn.WriteMessage(websocket.TextMessage, bytes); err != nil {
			log.Println("WriteMessage error:", err)
			break
		}
	}
}
