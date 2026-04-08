package chat

import (
	"encoding/json"
	"time"
)

func BuildChatMessage(userID uint, roomID uint, content string) []byte {
	msg := OutMessage{
		Type:      "chat",
		UserID:    userID,
		RoomID:    roomID,
		Content:   content,
		Timestamp: time.Now().Unix(),
	}
	data, _ := json.Marshal(msg)
	return data
}

func BuildTypingMessage(userID uint, roomID uint) []byte {
	msg := OutMessage{
		Type:      "typing",
		UserID:    userID,
		RoomID:    roomID,
		Timestamp: time.Now().Unix(),
	}
	data, _ := json.Marshal(msg)
	return data
}
