package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

const insertUser = `
	INSERT INTO public.users (
	    login,
	    password
	)
	VALUES ($1, $2)
	ON CONFLICT (login) DO NOTHING
	RETURNING id;
`

const findUser = `
	SELECT id, password
	FROM users
	WHERE login = $1;
`

const upsertToken = `
	INSERT INTO public.user_tokens (
		user_id,
		token
	)
	VALUES ($1, $2)
	ON CONFLICT (user_id)
	DO UPDATE SET
	    token = EXCLUDED.token,
	    created_at = CURRENT_TIMESTAMP
	RETURNING token;
`

const getUserIDByToken = `
	SELECT user_id
	FROM user_tokens
	WHERE token = $1;
`

type UserRepository struct {
	conn *sql.DB
}

func NewUserRepository(conn *sql.DB) *UserRepository {
	return &UserRepository{conn: conn}
}

func (r *UserRepository) RegisterUser(
	ctx context.Context,
	login string,
	passwordHash string,
) error {
	var id int64
	err := r.conn.QueryRowContext(
		ctx,
		insertUser,
		login,
		passwordHash,
	).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrLoginAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("register user: %w", err)
	}
	return nil
}

func (r *UserRepository) FindByLogin(ctx context.Context, login string) (ports.LoginUserOutput, error) {
	var user ports.LoginUserOutput
	err := r.conn.QueryRowContext(
		ctx,
		findUser,
		login,
	).Scan(
		&user.ID,
		&user.HashedPass,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return user, domain.ErrInvalidCredentials
	}
	if err != nil {
		return user, fmt.Errorf("login user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) UpsertToken(ctx context.Context, userID int, token string) error {
	_, err := r.conn.ExecContext(ctx, upsertToken, userID, token)
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) GetUserIDByToken(ctx context.Context, token string) (int, error) {
	var userID int
	err := r.conn.QueryRowContext(ctx, getUserIDByToken, token).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("user not found")
	}
	return userID, nil
}
