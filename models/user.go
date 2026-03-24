package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID       uint   `gorm:"primaryKey:autoIncrement;not null" json:"id"`
	Email    string `gorm:"uniqueIndex;not null;size:255" json:"email"`
	Password string `gorm:"not null;size:255" json:"-"` // Ẩn mật khẩu khi trả về JSON
	UserName string `gorm:"size:100" json:"user_name"`
	Role     string `gorm:"size:20;default:'user';index" json:"role"` // Thêm Role ở đây

	// Tracking login
	LoginCount  int        `gorm:"default:0" json:"login_count"`
	LastLoginAt *time.Time `gorm:"index" json:"last_login_at"`
	LastLoginIP string     `gorm:"size:45" json:"last_login_ip"`

	// Realtime info
	Status    string     `gorm:"size:50;default:'offline'" json:"status"` // online, offline, busy
	LastSeen  *time.Time `json:"last_seen"`
	AvatarURL string     `gorm:"size:255" json:"avatar_url"`

	// GORM Timestamps
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
