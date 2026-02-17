package handler

import (
	"AICHAT/llm"
	"context"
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
			break
		}
		println("Received:", string(message))
		userMsg := string(message)
		//LLM处理消息
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		resp, err := llm.GetChatResponse(ctx, userMsg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "LLM Generate Message Response Failed",
			})
		}
		if resp != "" {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(resp)); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"msg": "Write To WS Failed",
				})
				return
			}
		}
	}
}
