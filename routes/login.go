package routes

import (
	"chat-real-time-golang-backend/controller"

	"github.com/gin-gonic/gin"
)

func LoginRoutes(r *gin.Engine) {
	login := r.Group("/auth")
	{
		login.POST("/register", controller.Register)
		login.POST("/login", controller.Login)
	}
}
