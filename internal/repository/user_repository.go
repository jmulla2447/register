package repository

import (
	"context"
	"register/internal/models"

	"gorm.io/gorm"
)

type userRepo struct{ db *gorm.DB }

type LoginUserRepository interface {
	Register(ctx context.Context, u *models.User) error
}

func NewLoginUserRepository(db *gorm.DB) LoginUserRepository { return &userRepo{db} }

func (r *userRepo) Register(ctx context.Context, u *models.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}
