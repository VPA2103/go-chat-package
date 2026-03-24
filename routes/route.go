package routes

import (
	ws "chat-real-time-golang-backend/internal/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, hub *ws.Hub) {
	// 🌐 Route gốc
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Hello Gin!"})
	})

	LoginRoutes(r)
	ChatRoutes(r, hub)
	UserRoutes(r)
}
