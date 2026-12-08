package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Id         uint   `json:"id" gorm:"primaryKey"`
	UserName   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
	created_at time.Time
	updated_at time.Time
}
