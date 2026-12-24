package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBalanceRepositoryGetUserBalance(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getUserBalance)).
		WithArgs(userID).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"current",
				"withdrawn",
			}).AddRow(123, 234),
		)

	got, err := repo.GetUserBalance(context.Background(), userID)

	require.NoError(t, err)
	assert.InDelta(t, 1.23, got.Current, 0.001)
	assert.InDelta(t, 2.34, got.Withdrawn, 0.0001)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryGetUserBalanceNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getUserBalance)).
		WithArgs(userID).
		WillReturnError(sql.ErrNoRows)

	got, err := repo.GetUserBalance(context.Background(), userID)

	assert.Equal(t, domain.Balance{}, got, "response doesn't match")

	require.Error(t, err)
	assert.ErrorIs(t, err, sql.ErrNoRows)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryGetUserBalanceQueryError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getUserBalance)).
		WithArgs(userID).
		WillReturnError(ErrDB)

	got, err := repo.GetUserBalance(context.Background(), userID)

	assert.Equal(t, domain.Balance{}, got, "response doesn't match")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database is unavailable")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryGetUserWithdrawals(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getUserWithdrawals)).
		WithArgs(userID).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id",
				"user_id",
				"order",
				"sum",
				"processed_at",
			}).AddRow(1, userID, validOrderNumber, 123, time.Now()),
		)

	got, err := repo.GetUserWithdrawals(context.Background(), userID)

	require.NoError(t, err)
	assert.Equal(t, 1, len(got), "amount of rows doesn't match")
	assert.Equal(t, userID, got[0].UserID, "user identifier doesn't match")
	assert.InDelta(t, 1.23, got[0].Sum, 0.001)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryProcessWithdrawal(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	amount := 2.34
	amountInCents := int64(234)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(withdrawBalanceQuery)).
		WithArgs(userID, amountInCents).
		WillReturnResult(
			sqlmock.NewResult(0, 1),
		)

	mock.ExpectExec(regexp.QuoteMeta(insertWithdrawalQuery)).
		WithArgs(userID, validOrderNumber, amountInCents).
		WillReturnResult(
			sqlmock.NewResult(1, 1),
		)

	mock.ExpectCommit()

	err = repo.ProcessWithdrawal(
		context.Background(),
		userID,
		validOrderNumber,
		amount,
	)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryProcessWithdrawalBeginError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()
	repo := NewBalanceRepository(db, nil)

	mock.ExpectBegin().
		WillReturnError(ErrDB)

	err = repo.ProcessWithdrawal(
		context.Background(),
		userID,
		validOrderNumber,
		2.34,
	)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryProcessWithdrawalUpdateError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectBegin()

	mock.ExpectExec(regexp.QuoteMeta(withdrawBalanceQuery)).
		WithArgs(userID, int64(234)).
		WillReturnError(ErrDB)

	mock.ExpectRollback()
	err = repo.ProcessWithdrawal(
		context.Background(),
		userID,
		validOrderNumber,
		2.34,
	)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryProcessWithdrawalInsufficientFunds(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(withdrawBalanceQuery)).
		WithArgs(userID, int64(234)).
		WillReturnResult(
			sqlmock.NewResult(0, 0),
		)

	mock.ExpectRollback()

	err = repo.ProcessWithdrawal(
		context.Background(),
		userID,
		validOrderNumber,
		2.34,
	)

	assert.ErrorIs(t, err, domain.ErrInsufficientFunds)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryProcessWithdrawalRowsAffectedError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(withdrawBalanceQuery)).
		WithArgs(userID, int64(234)).
		WillReturnResult(
			sqlmock.NewErrorResult(ErrDB),
		)

	mock.ExpectRollback()

	err = repo.ProcessWithdrawal(
		context.Background(),
		userID,
		validOrderNumber,
		2.34,
	)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBalanceRepositoryProcessWithdrawalInsertError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewBalanceRepository(db, nil)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(withdrawBalanceQuery)).
		WithArgs(userID, int64(234)).
		WillReturnResult(
			sqlmock.NewResult(0, 1),
		)

	mock.ExpectExec(regexp.QuoteMeta(insertWithdrawalQuery)).
		WithArgs(userID, validOrderNumber, int64(234)).
		WillReturnError(ErrDB)

	mock.ExpectRollback()

	err = repo.ProcessWithdrawal(
		context.Background(),
		userID,
		validOrderNumber,
		2.34,
	)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}
