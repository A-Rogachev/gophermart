package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

const (
	loginMaxLength = 50
	bcryptMaxBytes = 72
)

type AuthService struct {
	repository ports.UserRepository
}

func NewAuthService(repo ports.UserRepository) *AuthService {
	return &AuthService{repository: repo}
}

func (s *AuthService) Login(ctx context.Context, user ports.RegisterUserInput) (string, error) {
	storedUser, err := s.repository.FindByLogin(ctx, user.Login)
	if err != nil {
		return "", err
	}
	err = bcrypt.CompareHashAndPassword([]byte(storedUser.HashedPass), []byte(user.Pass))
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}
	newToken, err := s.generateToken()
	if err != nil {
		return "", err
	}
	if err = s.repository.UpsertToken(ctx, storedUser.ID, newToken); err != nil {
		return "", err
	}
	return newToken, nil
}

func (s *AuthService) Register(ctx context.Context, user ports.RegisterUserInput) error {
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

func (s *AuthService) hashNewPassword(rawPass string) (string, error) {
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

func (s *AuthService) generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
