package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

const getNewOrders = `
	UPDATE public.orders
	SET at_work_until = CURRENT_TIMESTAMP + INTERVAL '30 seconds'
	WHERE status IN ('NEW', 'PROCESSING')
	AND (at_work_until IS NULL OR at_work_until < CURRENT_TIMESTAMP)
	RETURNING number;
`

const updateOrderProcessed = `
	UPDATE public.orders
	SET
	    status = $1::varchar,
		accrual = CASE
	        WHEN $1::varchar = 'PROCESSED' THEN $2
	        ELSE accrual
	    END,
	    at_work_until = CASE
	        WHEN $1::varchar IN ('NEW', 'PROCESSING')
	            THEN CURRENT_TIMESTAMP + INTERVAL '5 seconds'
	        ELSE NULL
	    END
	WHERE number = $3 AND status NOT IN ('PROCESSED', 'INVALID')
	RETURNING user_id;
`

const updateUserBalance = `
	UPDATE public.user_balances
	SET current = current + $1
	WHERE user_id = $2;
`

type AccrualRepository struct {
	conn   *sql.DB
	logger ports.Logger
}

func NewAccrualRepository(conn *sql.DB, logger ports.Logger) *AccrualRepository {
	return &AccrualRepository{conn: conn, logger: logger}
}

func (r *AccrualRepository) GetNewOrders(ctx context.Context) ([]string, error) {
	rows, err := r.conn.QueryContext(ctx, getNewOrders)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	numbers := make([]string, 0)
	for rows.Next() {
		var orderNumber string

		if err := rows.Scan(&orderNumber); err != nil {
			r.logger.Error(fmt.Errorf("order was skipped: %w", err).Error())
			continue // Пропущенный заказ будет снова проверен после истечения at_work_until
		}
		numbers = append(numbers, orderNumber)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return numbers, nil
}

func (r *AccrualRepository) UpdateAccrual(
	ctx context.Context,
	accrualUpdate domain.AccrualUpdate,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		r.logger.Error(err.Error())
		return err
	}
	defer tx.Rollback()

	var userID int

	err = tx.QueryRowContext(
		ctx,
		updateOrderProcessed,
		accrualUpdate.Status,
		int64(math.Round(accrualUpdate.Accrual*100)),
		accrualUpdate.Order,
	).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) { // Заказ уже имеет финальный статус или такого заказа нет.
		return nil
	}

	if err != nil {
		r.logger.Error(err.Error())
		return fmt.Errorf("update order: %w", err)
	}

	result, err := tx.ExecContext(
		ctx,
		updateUserBalance,
		int64(math.Round(accrualUpdate.Accrual*100)),
		userID,
	)
	if err != nil {
		r.logger.Error(err.Error())
		return fmt.Errorf("update balance: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		r.logger.Error(err.Error())
		return err
	}

	if affected != 1 {
		return fmt.Errorf("balance for user %d not found", userID)
	}

	return tx.Commit()
}
