package controller

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID.(uint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Không gửi password ra FE
	user.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"message": "Lấy thông tin người dùng thành công",
		"user":    user,
	})
}

func GetAllUsers(c *gin.Context) {
	var users []models.User

	if err := config.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch users",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Lấy danh sách user thành công",
		"users":   users,
	})
}
