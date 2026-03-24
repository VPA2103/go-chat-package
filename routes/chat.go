package routes

import (
	"chat-real-time-golang-backend/controller"
	ws "chat-real-time-golang-backend/internal/websocket"

	"github.com/gin-gonic/gin"
)

func ChatRoutes(r *gin.Engine, hub *ws.Hub) {
	chat := r.Group("/chat")
	{
		// API gửi tin nhắn 1:1
		chat.POST("/send", controller.SendMessageHandler(hub))
		// Lấy lịch sử chat 1:1
		chat.GET("/history", controller.ChatHistoryHandler())
	}
}
