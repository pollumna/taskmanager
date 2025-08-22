package services

import (
	"context"
	"errors"
	"github.com/pollumna/taskmanager/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (int, error)
	GetUser(ctx context.Context, id int) (models.User, error)
	UpdateUser(ctx context.Context, user models.User) error
	DeleteUser(ctx context.Context, id int) error
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func (s *UserService) CreateUser(ctx context.Context, user models.User) (int, error) {
	if user.Email == "" || user.PasswordHash == "" {
		return 0, errors.New("email and password required")
	}

	hashed, err := hashPassword(user.PasswordHash)
	if err != nil {
		return 0, err
	}

	return s.repo.CreateUser(ctx, models.User{
		Email:        user.Email,
		PasswordHash: hashed,
	})
}

func (s *UserService) GetUser(ctx context.Context, u models.User) (models.User, error) {
	user, err := s.repo.GetUser(ctx, int(u.ID))
	return user, err
}

func (s *UserService) UpdateUser(ctx context.Context, u models.User) error {
	user, err := s.repo.GetUser(ctx, int(u.ID))
	if err != nil {
		return err
	}
	if user.PasswordHash == u.PasswordHash {
		return errors.New("passwords match")
	}

	return s.repo.UpdateUser(ctx, u)
}

func (s *UserService) DeleteUser(ctx context.Context, id int) error {
	return s.repo.DeleteUser(ctx, id)
}
