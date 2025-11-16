package service

import (
	"context"
	"errors"
	"github.com/ingfosbreak/go-auth/internal/repository"
	"github.com/ingfosbreak/go-auth/internal/domain"
    "golang.org/x/crypto/bcrypt"
    // "github.com/golang-jwt/jwt/v5"
    // "time"
)

type UserService interface {
	Register(ctx context.Context, email, password string) error
	Login(ctx context.Context, email, password string) (*domain.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Register(ctx context.Context, email, password string) error {
	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	
	// Save user
	user := domain.User{
		Email:    email,
		Password: string(hashed),
	}

	return s.repo.Create(ctx, user)
}

func (s *userService) Login(ctx context.Context, email, password string) (*domain.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("user not found!")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("invalid password!")
	}

	return user, nil
}