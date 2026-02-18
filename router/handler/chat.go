package handler

import (
	"AICHAT/llm"
	"context"
	"fmt"
	"net/http"
	"strconv"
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
	charIdStr := c.Query("charId")
	charId, err := strconv.Atoi(charIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "Invalidate Character Id",
		})
		return
	}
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
		//通过一个作用域确保cancel立即执行
		err = func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			resp, err := llm.GetChatResponse(ctx, charId, userMsg)
			if err != nil {
				return err
			}
			if resp != "" {
				if err := conn.WriteMessage(websocket.TextMessage, []byte(resp)); err != nil {
					return err
				}
			}
			return nil
		}()
		if err != nil {
			errMsg := fmt.Sprintf(`{"error": "LLM_ERROR", "detail": "%v"}`, err)
			_ = conn.WriteMessage(websocket.TextMessage, []byte(errMsg))
		}
	}
}
