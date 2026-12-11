package services

// import (
// 	"context"
// 	"crypto/rand"
// 	"encoding/base64"
// 	"errors"
// 	"fmt"
// 	"unicode/utf8"

// 	"github.com/A-Rogachev/gophermart/internal/core/domain"
// 	"github.com/A-Rogachev/gophermart/internal/core/ports"
// 	"golang.org/x/crypto/bcrypt"
// )

// const (
// 	loginMaxLength = 50
// 	bcryptMaxBytes = 72
// )

// type UserService struct {
// 	repository ports.UserRepository
// }

// func NewUserService(repo ports.UserRepository) *UserService {
// 	return &UserService{repository: repo}
// }

// func (s *UserService) Login(ctx context.Context, user ports.RegisterUserInput) (string, error) {
// 	storedUser, err := s.repository.FindByLogin(ctx, user.Login)
// 	if err != nil {
// 		return "", err
// 	}
// 	err = bcrypt.CompareHashAndPassword([]byte(storedUser.HashedPass), []byte(user.Pass))
// 	if err != nil {
// 		return "", domain.InvalidCredentials
// 	}
// 	newToken, err := s.generateToken()
// 	if err != nil {
// 		return "", err
// 	}
// 	if err = s.repository.UpsertToken(ctx, storedUser.Id, newToken); err != nil {
// 		return "", err
// 	}
// 	return newToken, nil
// }

// func (s *UserService) Register(ctx context.Context, user ports.RegisterUserInput) error {
// 	if utf8.RuneCountInString(user.Login) > loginMaxLength || user.Login == "" {
// 		return errors.New("incorrect login length")
// 	}
// 	passHash, err := s.hashNewPassword(user.Pass)
// 	if err != nil {
// 		return err
// 	}
// 	if err := s.repository.RegisterUser(ctx, user.Login, passHash); err != nil {
// 		return err
// 	}
// 	return nil
// }

// func (s *UserService) hashNewPassword(rawPass string) (string, error) {
// 	if len(rawPass) > bcryptMaxBytes {
// 		return "", fmt.Errorf("password is too long")
// 	}
// 	hash, err := bcrypt.GenerateFromPassword(
// 		[]byte(rawPass),
// 		bcrypt.DefaultCost,
// 	)
// 	if err != nil {
// 		return "", fmt.Errorf("hash password: %w", err)
// 	}

// 	return string(hash), nil
// }

// func (s *UserService) generateToken() (string, error) {
// 	b := make([]byte, 32)
// 	if _, err := rand.Read(b); err != nil {
// 		return "", err
// 	}
// 	return base64.RawURLEncoding.EncodeToString(b), nil
// }
