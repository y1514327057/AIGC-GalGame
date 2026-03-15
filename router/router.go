package router

import (
	"AICHAT/router/handler"

	"github.com/gin-gonic/gin"
)

// 路由器
func InitRouter(r *gin.Engine) {
	api := r.Group("/v1")
	{
		//WS连接
		api.GET("/ws", handler.HandleWebSocket)
		//获取好友列表
		api.GET("/friends", handler.GetFriends)
		//获取历史聊天记录--首屏加载
		api.POST("/history", handler.GetHistoryChat)
		//创建人设one2one
		api.POST("/save", handler.SavePersona)
		//初始化C++的Websocket连接
		api.GET("/wsc", handler.Cconnection)
	}
	r.POST("/msg", handler.HandleQQMessage)
}
