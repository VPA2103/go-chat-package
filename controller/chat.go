package controller

import (
	"chat-real-time-golang-backend/config"
	ws "chat-real-time-golang-backend/internal/websocket"
	"chat-real-time-golang-backend/models"
	"chat-real-time-golang-backend/room"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// POST /api/chat/send
func SendMessageHandler(hub *ws.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			TargetUserID uint   `json:"target_user_id"`
			Content      string `json:"content"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		senderID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		// 1. Generate deterministic room ID
		roomID := room.GeneratePrivateRoomID(senderID.(uint), body.TargetUserID)

		// 2. Save message
		msg := models.Message{
			RoomID:    roomID,
			SenderID:  senderID.(uint),
			Content:   body.Content,
			Type:      "text",
			CreatedAt: time.Now(),
		}
		if err := config.DB.Create(&msg).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot save message"})
			return
		}

		// 3. Build WS payload
		out := ws.BuildChatMessage(&ws.Client{
			UserID: senderID.(uint),
			RoomID: roomID,
			Hub:    hub,
		}, body.Content)

		// 4. Broadcast nếu có người đang online
		hub.Broadcast <- ws.Message{
			Room: roomID,
			Data: out,
		}

		c.JSON(http.StatusOK, gin.H{"status": "sent", "room": roomID})
	}
}

// GET /api/chat/history?target_user_id=...
func ChatHistoryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		targetStr := c.Query("target_user_id")
		targetID, err := strconv.ParseUint(targetStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid target_user_id"})
			return
		}

		senderID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		roomID := room.GeneratePrivateRoomID(senderID.(uint), uint(targetID))

		var messages []models.Message
		if err := config.DB.Where("room_id = ?", roomID).Order("created_at asc").Find(&messages).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot fetch messages"})
			return
		}

		c.JSON(http.StatusOK, messages)
	}
}
