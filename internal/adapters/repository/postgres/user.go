package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

var ErrLoginAlreadyExists = errors.New("user with this login already exists")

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
		return ErrLoginAlreadyExists
	}

	if err != nil {
		return fmt.Errorf("register user: %w", err)
	}

	return nil
}
