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

const (
	userLogin    = "user"
	userPassword = "hashed-password"
	userToken    = "token-123"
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

	t.Parallel()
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

	t.Parallel()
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

	t.Parallel()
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

	t.Parallel()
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
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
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

func TestAuthRepositoryRegisterAndAuthenticate(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(insertUser)).
		WithArgs(userLogin, userPassword).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).
				AddRow(1),
		)

	mock.ExpectQuery(regexp.QuoteMeta(upsertToken)).
		WithArgs(1, userToken).
		WillReturnRows(
			sqlmock.NewRows([]string{"token"}).
				AddRow(userToken),
		)

	mock.ExpectExec(regexp.QuoteMeta(createZeroBalance)).
		WithArgs(1, 0, 0).
		WillReturnResult(
			sqlmock.NewResult(0, 1),
		)

	mock.ExpectCommit()

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

// ошибка в начале транзакции
func TestAuthRepositoryRegisterAndAuthenticateBeginError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin().
		WillReturnError(ErrDB)

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

// пользователь уже сущеcтвует
func TestAuthRepositoryRegisterAndAuthenticateLoginAlreadyExists(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(insertUser)).
		WithArgs("user", "hashed-password").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectRollback()

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	assert.ErrorIs(t, err, domain.ErrLoginAlreadyExists)
	require.NoError(t, mock.ExpectationsWereMet())
}

// ошибка при создании пользователя
func TestAuthRepositoryRegisterAndAuthenticateInsertUserError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(insertUser)).
		WithArgs("user", "hashed-password").
		WillReturnError(ErrDB)

	mock.ExpectRollback()

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

// ошибка при сохранении токена
func TestAuthRepositoryRegisterAndAuthenticateUpsertTokenError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(insertUser)).
		WithArgs("user", "hashed-password").
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).
				AddRow(1),
		)

	mock.ExpectQuery(regexp.QuoteMeta(upsertToken)).
		WithArgs(1, "token-123").
		WillReturnError(ErrDB)

	mock.ExpectRollback()

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

// ошибка при создании нулевого баланса
func TestAuthRepositoryRegisterAndAuthenticateCreateBalanceError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(insertUser)).
		WithArgs("user", "hashed-password").
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).
				AddRow(1),
		)

	mock.ExpectQuery(regexp.QuoteMeta(upsertToken)).
		WithArgs(1, "token-123").
		WillReturnRows(
			sqlmock.NewRows([]string{"token"}).
				AddRow("token-123"),
		)

	mock.ExpectExec(regexp.QuoteMeta(createZeroBalance)).
		WithArgs(1, 0, 0).
		WillReturnError(ErrDB)

	mock.ExpectRollback()

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

// ошибка при коммите
func TestAuthRepositoryRegisterAndAuthenticateCommitError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewAuthRepository(db, nil)

	mock.ExpectBegin()

	mock.ExpectQuery(regexp.QuoteMeta(insertUser)).
		WithArgs(userLogin, userPassword).
		WillReturnRows(
			sqlmock.NewRows([]string{"id"}).
				AddRow(1),
		)

	mock.ExpectQuery(regexp.QuoteMeta(upsertToken)).
		WithArgs(userID, userToken).
		WillReturnRows(
			sqlmock.NewRows([]string{"token"}).
				AddRow(userToken),
		)

	mock.ExpectExec(regexp.QuoteMeta(createZeroBalance)).
		WithArgs(1, 0, 0).
		WillReturnResult(
			sqlmock.NewResult(0, 1),
		)

	mock.ExpectCommit().
		WillReturnError(ErrDB)

	err = repo.RegisterAndAuthenticate(
		context.Background(),
		userLogin,
		userPassword,
		userToken,
	)

	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}
