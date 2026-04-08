package websocket

import (
	"chat-real-time-golang-backend/config"
	"chat-real-time-golang-backend/models"
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var Rdb *redis.Client
var ctx = context.Background()

//func BuildChatMessage(c *Client, content string) []byte {
//	msg := OutMessage{
//		Type:      "chat",
//		UserID:    c.UserID,
//		RoomID:    c.RoomID,
//		Content:   content,
//		Timestamp: time.Now().Unix(),
//	}
//
//	data, _ := json.Marshal(msg)
//	return data
//}
//
//func BuildTypingMessage(c *Client) []byte {
//	msg := OutMessage{
//		Type:      "typing",
//		UserID:    c.UserID,
//		RoomID:    c.RoomID,
//		Timestamp: time.Now().Unix(),
//	}
//
//	data, _ := json.Marshal(msg)
//	return data
//}

func HandleDisconnect(c *Client) {
	// broadcast offline event
	msg := map[string]interface{}{
		"type":      "presence",
		"user_id":   c.UserID,
		"room":      c.RoomID,
		"status":    "offline",
		"timestamp": time.Now().Unix(),
	}

	data, _ := json.Marshal(msg)

	c.Hub.Broadcast <- Message{
		Room: c.RoomID,
		Data: data,
	}
}

func SaveMessageToDB(c *Client, content string) {
	// 1. Tạo room nếu chưa có
	room := models.Room{
		ID:        c.RoomID,
		Type:      "private",
		CreatedBy: c.UserID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := config.DB.FirstOrCreate(&room, models.Room{ID: c.RoomID}).Error; err != nil {
		log.Println("create room error:", err)
		return
	}

	// 2. Save message
	msg := models.Message{
		RoomID:    c.RoomID,
		SenderID:  c.UserID,
		Content:   content,
		Type:      "text",
		CreatedAt: time.Now(),
	}
	if err := config.DB.Create(&msg).Error; err != nil {
		log.Println("save message error:", err)
	}
}

func PublishRedis(room uint, data []byte) {
	if Rdb == nil {
		return
	}

	channel := "chat:" + strconv.FormatUint(uint64(room), 10)

	err := Rdb.Publish(ctx, channel, data).Err()
	if err != nil {
		log.Println("Redis publish error:", err)
	}
}
