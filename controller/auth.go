package controller

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/dto"
	"chat-real-time-golang-backend/models"
	"chat-real-time-golang-backend/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	var req dto.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// check exists
	var existing models.User
	if err := config.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email already exists"})
		return
	}

	// hash password
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	user := models.User{
		Email:    req.Email,
		Password: string(hash),
		UserName: req.UserName,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create user failed"})
		return
	}

	token, _ := utils.GenerateToken(user.ID, user.UserName, user.Role)
	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"token": token,
	})
}

func UpdateLoginActivity(user *models.User, ip string) error {
	now := time.Now()
	user.LastLoginAt = &now
	user.LoginCount += 1
	user.LastLoginIP = ip

	return config.DB.Save(user).Error
}

func Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	// compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if err := UpdateLoginActivity(&user, c.ClientIP()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot update login activity"})
		return
	}

	token, _ := utils.GenerateToken(user.ID, user.UserName, user.Role)
	c.JSON(http.StatusOK, gin.H{
		"user":  user,
		"token": token,
	})
}
