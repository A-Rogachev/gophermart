package repository

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type AccrualRepositoryTestLogger struct {
	errors []string
}

func (l *AccrualRepositoryTestLogger) Info(string)  {}
func (l *AccrualRepositoryTestLogger) Debug(string) {}
func (l *AccrualRepositoryTestLogger) Error(message string) {
	l.errors = append(l.errors, message)
}

func TestAccrualRepositoryGetNewOrders(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	logger := &AccrualRepositoryTestLogger{}
	repo := NewAccrualRepository(db, logger)
	mock.ExpectQuery(regexp.QuoteMeta(getNewOrders)).
		WillReturnRows(
			sqlmock.NewRows([]string{"number"}).
				AddRow(validOrderNumber).
				AddRow("123123"),
		)

	got, err := repo.GetNewOrders(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{validOrderNumber, "123123"}, got)
	assert.Empty(t, logger.errors)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAccrualRepositoryGetNewOrdersEmpty(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAccrualRepository(db, &AccrualRepositoryTestLogger{})

	mock.ExpectQuery(regexp.QuoteMeta(getNewOrders)).
		WillReturnRows(
			sqlmock.NewRows([]string{"number"}),
		)

	got, err := repo.GetNewOrders(context.Background())

	require.NoError(t, err)

	assert.Empty(t, got)
	assert.NotNil(t, got)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestAccrualRepositoryGetNewOrdersQueryError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewAccrualRepository(db, &AccrualRepositoryTestLogger{})

	mock.ExpectQuery(regexp.QuoteMeta(getNewOrders)).
		WillReturnError(ErrDB)

	got, err := repo.GetNewOrders(context.Background())

	assert.Nil(t, got)
	assert.ErrorIs(t, err, ErrDB)

	require.NoError(t, mock.ExpectationsWereMet())
}
