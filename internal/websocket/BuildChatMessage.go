package websocket

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/models"
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client
var ctx = context.Background()

func BuildChatMessage(c *Client, content string) []byte {
	msg := OutMessage{
		Type:      "chat",
		UserID:    c.UserID,
		Room:      c.Room,
		Content:   content,
		Timestamp: time.Now().Unix(),
	}

	data, _ := json.Marshal(msg)
	return data
}

func BuildTypingMessage(c *Client) []byte {
	msg := OutMessage{
		Type:      "typing",
		UserID:    c.UserID,
		Room:      c.Room,
		Timestamp: time.Now().Unix(),
	}

	data, _ := json.Marshal(msg)
	return data
}

func HandleDisconnect(c *Client) {
	// broadcast offline event
	msg := map[string]interface{}{
		"type":      "presence",
		"user_id":   c.UserID,
		"room":      c.Room,
		"status":    "offline",
		"timestamp": time.Now().Unix(),
	}

	data, _ := json.Marshal(msg)

	c.Hub.Broadcast <- Message{
		Room: c.Room,
		Data: data,
	}
}

func SaveMessageToDB(c *Client, content string) {
	if config.DB == nil {
		return
	}

	msg := models.Message{
		Room:      c.Room,
		UserID:    c.UserID,
		Content:   content,
		CreatedAt: time.Now(),
	}

	if err := config.DB.Create(&msg).Error; err != nil {
		log.Println("DB error:", err)
	}
}

func PublishRedis(room string, data []byte) {
	if Rdb == nil {
		return
	}

	err := Rdb.Publish(ctx, "chat:"+room, data).Err()
	if err != nil {
		log.Println("Redis publish error:", err)
	}
}
