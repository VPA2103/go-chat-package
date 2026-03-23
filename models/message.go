package models

import "time"

type Message struct {
	ID        uint `gorm:"primaryKey"`
	Room      string
	UserID    string
	Content   string
	CreatedAt time.Time
}
