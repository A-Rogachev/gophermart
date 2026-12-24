package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderRepositoryGetOrdersByUserID(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getOrders)).
		WithArgs(userID).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"user_id",
				"number",
				"status",
				"accrual",
				"uploaded_at",
			}).AddRow(userID, validOrderNumber, "NEW", 0, time.Now()),
		)

	got, err := repo.GetOrdersByUserID(context.Background(), userID)

	require.NoError(t, err)
	assert.Equal(t, 1, len(got), "amount of rows doesn't match")
	assert.Equal(t, 1, got[0].UserID, "user identifier doesn't match")
	assert.InDelta(t, 0, got[0].Accrual, 0.001)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositoryOrdersByUserIDNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getOrders)).
		WithArgs(userID).
		WillReturnError(sql.ErrNoRows)

	got, err := repo.GetOrdersByUserID(context.Background(), userID)

	assert.Nil(t, got, "response doesn't match")

	require.Error(t, err)
	assert.ErrorIs(t, err, sql.ErrNoRows)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositoryGetOrdersQueryError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	mock.ExpectQuery(regexp.QuoteMeta(getOrders)).
		WithArgs(userID).
		WillReturnError(ErrDB)

	got, err := repo.GetOrdersByUserID(context.Background(), userID)

	assert.Nil(t, got, "response doesn't match")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "database is unavailable")

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositorySaveOrder(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	order := ports.CreateOrderInput{
		UserID: userID,
		Number: validOrderNumber,
	}

	mock.ExpectExec(regexp.QuoteMeta(insertOrder)).
		WithArgs(order.UserID, order.Number).
		WillReturnResult(
			sqlmock.NewResult(1, 1),
		)

	err = repo.SaveOrder(context.Background(), order)

	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositorySaveOrderExecError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	order := ports.CreateOrderInput{
		UserID: userID,
		Number: validOrderNumber,
	}

	mock.ExpectExec(regexp.QuoteMeta(insertOrder)).
		WithArgs(order.UserID, order.Number).
		WillReturnError(ErrDB)

	err = repo.SaveOrder(context.Background(), order)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositorySaveOrderRowsAffectedError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	order := ports.CreateOrderInput{
		UserID: userID,
		Number: validOrderNumber,
	}

	mock.ExpectExec(regexp.QuoteMeta(insertOrder)).
		WithArgs(order.UserID, order.Number).
		WillReturnResult(
			sqlmock.NewErrorResult(ErrDB),
		)

	err = repo.SaveOrder(context.Background(), order)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositorySaveOrderSameUser(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	order := ports.CreateOrderInput{
		UserID: userID,
		Number: validOrderNumber,
	}

	mock.ExpectExec(regexp.QuoteMeta(insertOrder)).
		WithArgs(order.UserID, order.Number).
		WillReturnResult(
			sqlmock.NewResult(0, 0),
		)

	mock.ExpectQuery(regexp.QuoteMeta(getUserIDbyOrder)).
		WithArgs(order.Number).
		WillReturnRows(
			sqlmock.NewRows([]string{"user_id"}).
				AddRow(order.UserID),
		)

	err = repo.SaveOrder(context.Background(), order)

	assert.ErrorIs(t, err, domain.ErrSameUserOrder)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositorySaveOrderOtherUser(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	order := ports.CreateOrderInput{
		UserID: userID,
		Number: validOrderNumber,
	}

	otherUserID := userID + 1

	mock.ExpectExec(regexp.QuoteMeta(insertOrder)).
		WithArgs(order.UserID, order.Number).
		WillReturnResult(
			sqlmock.NewResult(0, 0),
		)

	mock.ExpectQuery(regexp.QuoteMeta(getUserIDbyOrder)).
		WithArgs(order.Number).
		WillReturnRows(
			sqlmock.NewRows([]string{"user_id"}).
				AddRow(otherUserID),
		)

	err = repo.SaveOrder(context.Background(), order)

	assert.ErrorIs(t, err, domain.ErrOtherUserOrder)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestOrderRepositorySaveOrderFindOwnerError(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	t.Parallel()
	db, mock, err := sqlmock.New()
	require.NoError(t, err, ErrCreatingStubConnectionMsg)
	defer db.Close()

	repo := NewOrderRepository(db, nil)

	order := ports.CreateOrderInput{
		UserID: userID,
		Number: validOrderNumber,
	}

	mock.ExpectExec(regexp.QuoteMeta(insertOrder)).
		WithArgs(order.UserID, order.Number).
		WillReturnResult(
			sqlmock.NewResult(0, 0),
		)

	mock.ExpectQuery(regexp.QuoteMeta(getUserIDbyOrder)).
		WithArgs(order.Number).
		WillReturnError(ErrDB)

	err = repo.SaveOrder(context.Background(), order)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrDB)
	require.NoError(t, mock.ExpectationsWereMet())
}
