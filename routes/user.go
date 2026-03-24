package routes

import (
	"chat-real-time-golang-backend/controller"
	"chat-real-time-golang-backend/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {
	user := r.Group("/api/user")
	{
		user.GET("/me", middleware.AuthMiddleware(), controller.GetCurrentUser)
		user.GET("/all", controller.GetAllUsers)
	}
}
