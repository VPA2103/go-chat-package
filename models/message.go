package models

import "time"

type Message struct {
	ID        uint      `gorm:"primaryKey"`
	RoomID    uint      `gorm:"index:idx_room_created"`
	SenderID  uint      `gorm:"index"` // FK → User.ID
	Content   string    `gorm:"type:text"`
	Type      string    `gorm:"size:20;default:'text'"` // text, image, file, system...
	CreatedAt time.Time `gorm:"index:idx_room_created"`

	Room   Room `gorm:"foreignKey:RoomID"`
	Sender User `gorm:"foreignKey:SenderID"`
}

type MessageReadReceipt struct {
	MessageID uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"primaryKey"`
	ReadAt    time.Time `gorm:"index"`
}
