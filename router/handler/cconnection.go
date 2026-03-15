package handler

import "C"
import (
	"AICHAT/model"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// 定义升级配置
var upgraderC = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}
var SendChan = make(chan model.WSResponse, 100)

func Cconnection(c *gin.Context) {
	//对C++发送的请求进行协议升级
	//升级为Websocket
	ws, err := upgraderC.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	//开启和C++的双向通道
	//创建发送缓冲通道
	//写
	go func() {
		for resp := range SendChan {
			err := ws.WriteJSON(resp)
			if err != nil {
				log.Printf("写入失败", err)
				return
			}
		}
	}()
	//读
	for {
		_, message, err := ws.ReadMessage()
		if err != nil {
			log.Printf("C++Ws Connection ReadMessage Failed")
			break
		}
		//TODO处理
		fmt.Printf("message:%v", message)
	}
}
