package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthRepositoryGetUserIDByToken(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	token := "some_token"
	mock.ExpectQuery(regexp.QuoteMeta(getUserIDByToken)).
		WithArgs(token).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"user_id",
			}).AddRow(userID),
		)

	got, err := repo.GetUserIDByToken(context.Background(), token)
	assert.Equal(t, got, userID, "user identifier doesn't match")
	require.NoError(t, err)
}

func TestAuthRepositoryGetUserIDByTokenNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	token := "unknown-token"
	mock.ExpectQuery(regexp.QuoteMeta(getUserIDByToken)).
		WithArgs(token).
		WillReturnError(sql.ErrNoRows)

	got, err := repo.GetUserIDByToken(context.Background(), token)

	assert.Equal(t, 0, got, "user identifier doesn't match")

	require.Error(t, err)
	assert.EqualError(t, err, "user not found")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthRepositoryUpsertToken(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	userID := 1
	token := "new-token"

	mock.ExpectExec(regexp.QuoteMeta(upsertToken)).
		WithArgs(userID, token).
		WillReturnResult(
			sqlmock.NewResult(0, 1),
		)

	err = repo.UpsertToken(
		context.Background(),
		userID,
		token,
	)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthRepositoryUpsertTokenError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)
	userID, token := 1, "new-token"

	mock.ExpectExec(regexp.QuoteMeta(upsertToken)).
		WithArgs(userID, token).
		WillReturnError(ErrDB)

	err = repo.UpsertToken(context.Background(), userID, token)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthRepositoryFindByLogin(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	login := "user"
	hashedPassword := "hashed-password"

	mock.ExpectQuery(regexp.QuoteMeta(findUser)).
		WithArgs(login).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"password",
			}).AddRow(
				1,
				hashedPassword,
			),
		)

	got, err := repo.FindByLogin(context.Background(), login)

	require.NoError(t, err)
	assert.Equal(t, ports.LoginUserOutput{ID: 1, HashedPass: hashedPassword}, got, "response doesn't match")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthRepositoryFindByLoginNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)
	login := "unknown-user"

	mock.ExpectQuery(regexp.QuoteMeta(findUser)).
		WithArgs(login).
		WillReturnError(sql.ErrNoRows)

	got, err := repo.FindByLogin(
		context.Background(),
		login,
	)

	assert.Equal(t, ports.LoginUserOutput{}, got)
	assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthRepositoryFindByLoginQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewAuthRepository(db, nil)
	login := "user"

	mock.ExpectQuery(regexp.QuoteMeta(findUser)).
		WithArgs(login).
		WillReturnError(ErrDB)

	got, err := repo.FindByLogin(context.Background(), login)

	assert.Equal(t, ports.LoginUserOutput{}, got)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}
