package db

import (
	"chat-real-time-golang-backend/models"
	"time"

	"gorm.io/gorm"
)

type GormRepo struct {
	DB *gorm.DB // 👈 field private (lowercase)
}

func NewGormRepo(db *gorm.DB) *GormRepo {
	return &GormRepo{DB: db}
}

func (r *GormRepo) EnsureRoom(roomID uint, userID uint) error {
	room := models.Room{
		ID:        roomID,
		Type:      "private",
		CreatedBy: userID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return r.DB.FirstOrCreate(&room, models.Room{ID: roomID}).Error
}

func (r *GormRepo) SaveMessage(roomID uint, senderID uint, content string) error {
	msg := models.Message{
		RoomID:    roomID,
		SenderID:  senderID,
		Content:   content,
		Type:      "text",
		CreatedAt: time.Now(),
	}

	return r.DB.Create(&msg).Error
}
