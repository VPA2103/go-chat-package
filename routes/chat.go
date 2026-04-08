package routes

import (
	"chat-real-time-golang-backend/controller"
	"chat-real-time-golang-backend/middleware"
	"chat-real-time-golang-backend/pkg/chat"
	ws "chat-real-time-golang-backend/pkg/chat/websocket"

	"github.com/gin-gonic/gin"
)

func ChatRoutes(r *gin.Engine, hub *ws.Hub, svc *chat.Service) {
	chat := r.Group("/chat").Use(middleware.AuthMiddleware())
	{
		// API gửi tin nhắn 1:1
		chat.POST("/send", controller.SendMessageHandler(hub, svc))
		// Lấy lịch sử chat 1:1
		chat.GET("/history", controller.ChatHistoryHandler())
	}
}
