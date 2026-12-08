package service

import (
	"context"
	"errors"
	"register/internal/models"
	"register/internal/repository"
)

type UserService struct {
	repo repository.LoginUserRepository
}

func NewUserService(r repository.LoginUserRepository) *UserService { return &UserService{r} }

func (s *UserService) Register(ctx context.Context, name, password string) (*models.User, error) {
	if name == "" || password == "" {
		return nil, errors.New("name and password are required")
	}
	u := &models.User{UserName: name, Password: password}
	if err := s.repo.Register(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}
