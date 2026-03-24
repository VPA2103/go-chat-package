package models

import "time"

type Room struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	Type      string
	CreatedBy uint
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RoomParticipant struct {
	RoomID   uint `gorm:"primaryKey"`
	UserID   uint `gorm:"primaryKey"`
	JoinedAt time.Time
	Role     string `gorm:"size:20;default:'member'"`
}
