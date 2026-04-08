package routes

import (
	"chat-real-time-golang-backend/pkg/chat"
	ws "chat-real-time-golang-backend/pkg/chat/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, hub *ws.Hub, svc *chat.Service) {
	// 🌐 Route gốc
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Hello Gin!"})
	})

	LoginRoutes(r)
	ChatRoutes(r, hub, svc)
	UserRoutes(r)
}
