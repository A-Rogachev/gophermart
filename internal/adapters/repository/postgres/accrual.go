package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
)

type AccrualRepository struct {
	conn *sql.DB
}

const getNewOrders = `
	UPDATE public.orders
	SET at_work_until = CURRENT_TIMESTAMP + INTERVAL '300 seconds'
	WHERE status IN ('NEW', 'PROCESSING')
	AND (at_work_until IS NULL OR at_work_until < CURRENT_TIMESTAMP)
	RETURNING number;
`

const updateOrderProcessed = `
	UPDATE public.orders
	SET
	    status = $1,
	    accrual = $2
	WHERE number = $3 AND status NOT IN ('PROCESSED', 'INVALID')
	RETURNING user_id;
`

const updateUserBalance = `
	UPDATE public.user_balances
	SET current = current + $1
	WHERE user_id = $2;
`

func NewAccrualRepository(conn *sql.DB) *AccrualRepository {
	return &AccrualRepository{conn: conn}
}

func (r *AccrualRepository) GetNewOrders(ctx context.Context) ([]string, error) {
	rows, err := r.conn.QueryContext(ctx, getNewOrders)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var numbers []string
	for rows.Next() {
		var orderNumber string

		if err := rows.Scan(&orderNumber); err != nil {
			continue // Пропущенный заказ будет снова проверен после интервала
		}
		numbers = append(numbers, orderNumber)
	}
	return numbers, nil
}

func (r *AccrualRepository) UpdateAccrual(
	ctx context.Context,
	accrualUpdate domain.AccrualUpdate,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var userID int

	err = tx.QueryRowContext(
		ctx,
		updateOrderProcessed,
		accrualUpdate.Status,
		accrualUpdate.Accrual,
		accrualUpdate.Order,
	).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) { // Заказ уже имеет финальный статус или такого заказа нет.
		return nil
	}

	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	result, err := tx.ExecContext(
		ctx,
		updateUserBalance,
		accrualUpdate.Accrual,
		userID,
	)
	if err != nil {
		return fmt.Errorf("update balance: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected != 1 {
		return fmt.Errorf("balance for user %d not found", userID)
	}

	return tx.Commit()
}
