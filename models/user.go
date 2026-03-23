package models

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"uniqueIndex;not null"`
	Password  string `gorm:"not null"` // hashed
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
