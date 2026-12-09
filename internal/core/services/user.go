package services

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

const (
	loginMaxLength = 50
	bcryptMaxBytes = 72
)

type UserService struct {
	repository ports.UserRepository
}

func NewUserService(repo ports.UserRepository) *UserService {
	return &UserService{repository: repo}
}

func (s *UserService) Login(login string, password string) (string, error) {
	return "", nil
}

func (s *UserService) Register(ctx context.Context, user ports.RegisterUserInput) error {
	// логировать ошибки, пользователю не возвращать ошибки сервера
	if utf8.RuneCountInString(user.Login) > loginMaxLength || user.Login == "" {
		return errors.New("incorrect login length")
	}
	passHash, err := s.hashNewPassword(user.Pass)
	if err != nil {
		return err
	}
	if err := s.repository.RegisterUser(ctx, user.Login, passHash); err != nil {
		return err
	}
	return nil
}

func (s *UserService) hashNewPassword(rawPass string) (string, error) {
	if len(rawPass) > bcryptMaxBytes {
		return "", fmt.Errorf("password is too long")
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(rawPass),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hash), nil
}

// err := bcrypt.CompareHashAndPassword(
//     []byte(storedHash),
//     []byte(rawPass),
// )
