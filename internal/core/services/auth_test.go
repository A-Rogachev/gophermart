package services

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

type MockAuthRepository struct {
	findUser ports.LoginUserOutput
	findErr  error

	registerErr      error
	registerLogin    string
	registerPassword string
	registerToken    string

	upsertErr   error
	upsertUser  int
	upsertToken string
}

func (r *MockAuthRepository) RegisterAndAuthenticate(
	ctx context.Context,
	login string,
	password string,
	token string,
) error {
	r.registerLogin = login
	r.registerPassword = password
	r.registerToken = token

	return r.registerErr
}

func (r *MockAuthRepository) FindByLogin(ctx context.Context, login string) (ports.LoginUserOutput, error) {
	return r.findUser, r.findErr
}

func (r *MockAuthRepository) UpsertToken(ctx context.Context, userID int, token string) error {
	r.upsertUser = userID
	r.upsertToken = token

	return r.upsertErr
}

func (r *MockAuthRepository) GetUserIDByToken(ctx context.Context, token string) (int, error) {
	return 0, nil
}

func TestAuthServiceRegister(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name        string
		password    string
		repository  *MockAuthRepository
		wantErr     bool
		wantRepoErr bool
	}{
		{
			name:       "#1 successful registration",
			password:   "password",
			repository: &MockAuthRepository{registerErr: nil},
			wantErr:    false,
		},
		{
			name:        "#2 password is too long",
			password:    strings.Repeat("a", bcryptMaxBytes+1),
			repository:  &MockAuthRepository{registerErr: nil},
			wantErr:     true,
			wantRepoErr: false,
		},
		{
			name:        "#3 repository error",
			password:    "password",
			repository:  &MockAuthRepository{registerErr: errors.New("database error")},
			wantErr:     true,
			wantRepoErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewAuthService(test.repository)

			token, err := service.Register(
				context.Background(),
				ports.RegisterUserInput{
					Login:    "user",
					Password: test.password,
				},
			)

			assert.Equal(t, test.wantErr, err != nil)

			if test.wantErr {
				assert.Empty(t, token)
			} else {
				assert.NotEmpty(t, token)
				assert.Equal(t, "user", test.repository.registerLogin)
				assert.NotEmpty(t, test.repository.registerToken)

				assert.NotEqual(t, test.password, test.repository.registerPassword)

				hashErr := bcrypt.CompareHashAndPassword(
					[]byte(test.repository.registerPassword),
					[]byte(test.password),
				)
				assert.NoError(t, hashErr)
			}

			if test.wantRepoErr {
				assert.EqualError(t, err, "database error")
			}

			if !test.wantRepoErr && test.password == "password" && test.wantErr {
				assert.EqualError(t, err, "password is too long")
			}
		})
	}
}

func makePasswordHash(t *testing.T, password string) string {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	require.NoError(t, err)

	return string(hash)
}

func TestAuthServiceLogin(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	password := "password"
	passwordHash := makePasswordHash(t, password)
	updateTokenErr := errors.New("update token error")

	tests := []struct {
		name       string
		repository *MockAuthRepository
		inputPass  string
		wantErr    error
	}{
		{
			name: "successful login",
			repository: &MockAuthRepository{
				findUser: ports.LoginUserOutput{
					ID:         42,
					HashedPass: passwordHash,
				},
			},
			inputPass: password,
		},
		{
			name:       "user repository error",
			repository: &MockAuthRepository{findErr: domain.ErrInvalidCredentials},
			inputPass:  password,
			wantErr:    domain.ErrInvalidCredentials,
		},
		{
			name: "invalid password",
			repository: &MockAuthRepository{
				findUser: ports.LoginUserOutput{
					ID:         42,
					HashedPass: passwordHash,
				},
			},
			inputPass: "wrong-password",
			wantErr:   domain.ErrInvalidCredentials,
		},
		{
			name: "token update error",
			repository: &MockAuthRepository{
				findUser: ports.LoginUserOutput{
					ID:         42,
					HashedPass: passwordHash,
				},
				upsertErr: updateTokenErr,
			},
			inputPass: password,
			wantErr:   updateTokenErr,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewAuthService(test.repository)

			token, err := service.Login(
				context.Background(),
				ports.RegisterUserInput{Login: "user", Password: test.inputPass},
			)

			if test.wantErr == nil {
				require.NoError(t, err)
				assert.NotEmpty(t, token)
				assert.Equal(t, 42, test.repository.upsertUser)
				assert.Equal(t, token, test.repository.upsertToken)
				return
			}

			assert.Empty(t, token)
			assert.EqualError(t, err, test.wantErr.Error())
		})
	}
}
