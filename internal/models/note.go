package models

import (
	"time"
)

type Note struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Titel     string    `json:"title" gorm:"not null"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdateAt  time.Time `json:"updated_at"`
}
