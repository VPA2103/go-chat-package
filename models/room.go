package models

import "time"

type Room struct {
	ID        string
	Name      string
	Type      string // private | group
	CreatedBy string
	CreatedAt time.Time
}
