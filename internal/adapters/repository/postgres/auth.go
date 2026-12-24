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
	FROM public.users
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
	FROM public.user_tokens
	WHERE token = $1;
`

const createZeroBalance = `
	INSERT INTO public.user_balances
	(user_id, current, withdrawn)
	VALUES ($1, $2, $3);
`

type AuthRepository struct {
	conn   *sql.DB
	logger ports.Logger
}

func NewAuthRepository(conn *sql.DB, logger ports.Logger) *AuthRepository {
	return &AuthRepository{conn: conn, logger: logger}
}

func (r *AuthRepository) RegisterAndAuthenticate(
	ctx context.Context,
	login string,
	password string,
	token string,
) error {
	tx, err := r.conn.Begin()
	if err != nil {
		return err
	}

	// Создание пользователя
	var userID int
	err = tx.QueryRowContext(ctx, insertUser, login, password).Scan(&userID)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrLoginAlreadyExists
		} else {
			return fmt.Errorf("register user: %w", err)
		}
	}
	// Добавление токена
	err = tx.QueryRowContext(ctx, upsertToken, userID, token).Scan(&token)
	if err != nil {
		tx.Rollback()
		return err
	}
	// Создание нулевого баланса баллов
	_, err = tx.ExecContext(ctx, createZeroBalance, userID, 0, 0)
	if err != nil {
		tx.Rollback()
		return err
	}
	err = tx.Commit()
	if err != nil {
		return err
	}
	return nil
}

func (r *AuthRepository) FindByLogin(ctx context.Context, login string) (ports.LoginUserOutput, error) {
	var user ports.LoginUserOutput
	err := r.conn.QueryRowContext(
		ctx,
		findUser,
		login,
	).Scan(
		&user.ID,
		&user.HashedPass,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return user, domain.ErrInvalidCredentials
		} else {
			return user, fmt.Errorf("login user: %w", err)
		}
	}
	return user, nil
}

func (r *AuthRepository) UpsertToken(ctx context.Context, userID int, token string) error {
	_, err := r.conn.ExecContext(ctx, upsertToken, userID, token)
	if err != nil {
		return err
	}
	return nil
}

func (r *AuthRepository) GetUserIDByToken(ctx context.Context, token string) (int, error) {
	var userID int
	err := r.conn.QueryRowContext(ctx, getUserIDByToken, token).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return userID, errors.New("user not found")
	}
	return userID, nil
}
