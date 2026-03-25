package routes

import (
	"chat-real-time-golang-backend/controller"
	ws "chat-real-time-golang-backend/internal/websocket"
	"chat-real-time-golang-backend/middleware"

	"github.com/gin-gonic/gin"
)

func ChatRoutes(r *gin.Engine, hub *ws.Hub) {
	chat := r.Group("/chat").Use(middleware.AuthMiddleware())
	{
		// API gửi tin nhắn 1:1
		chat.POST("/send", controller.SendMessageHandler(hub))
		// Lấy lịch sử chat 1:1
		chat.GET("/history", controller.ChatHistoryHandler())
	}
}
