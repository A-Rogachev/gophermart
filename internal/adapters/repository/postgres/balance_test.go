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
