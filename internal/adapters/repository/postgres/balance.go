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

const getUserBalance = `
	SELECT current, withdrawn
	FROM user_balances
	WHERE user_id = $1;
`

const getUserWithdrawals = `
	SELECT id, user_id, "order", "sum", processed_at
	FROM withdrawals
	WHERE user_id = $1
	ORDER BY processed_at DESC;
`

const withdrawBalanceQuery = `
	UPDATE public.user_balances
	SET
	    current = current - $2,
	    withdrawn = withdrawn + $2
	WHERE user_id = $1
	  AND current >= $2
`

const insertWithdrawalQuery = `
	INSERT INTO public.withdrawals (user_id, "order", "sum", processed_at)
	VALUES ($1, $2, $3, CURRENT_TIMESTAMP);
`

type BalanceRepository struct {
	conn   *sql.DB
	logger ports.Logger
}

func NewBalanceRepository(conn *sql.DB, logger ports.Logger) *BalanceRepository {
	return &BalanceRepository{conn: conn, logger: logger}
}

func (r *BalanceRepository) GetUserBalance(
	ctx context.Context,
	userID int,
) (domain.Balance, error) {
	var balance domain.Balance
	var (
		current    int
		withdrawal int
	)
	err := r.conn.QueryRowContext(
		ctx,
		getUserBalance,
		userID,
	).Scan(&current, &withdrawal)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return balance, fmt.Errorf("get user -%d- balance: %w", userID, err)
		}
		return balance, fmt.Errorf("get user -%d- balance: %w", userID, err)
	}
	balance.Current = float64(current) / 100
	balance.Withdrawn = float64(withdrawal) / 100
	return balance, nil
}

func (r *BalanceRepository) GetUserWithdrawals(
	ctx context.Context,
	userID int,
) ([]domain.Withdrawal, error) {
	rows, err := r.conn.QueryContext(ctx, getUserWithdrawals, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ws []domain.Withdrawal
	for rows.Next() {
		var wd domain.Withdrawal
		var withDrawal int
		if err := rows.Scan(
			&wd.ID,
			&wd.UserID,
			&wd.Order,
			&withDrawal,
			&wd.ProcessedAt,
		); err != nil {
			return nil, fmt.Errorf("user -%d- withdraw -%d-: %w", wd.ID, userID, err)
		}
		wd.Sum = float64(withDrawal) / 100
		ws = append(ws, wd)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ws, nil
}

func (r *BalanceRepository) ProcessWithdrawal(
	ctx context.Context,
	userID int,
	orderNumber string,
	amount float64,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin withdrawal: %w", err)
	}
	defer tx.Rollback()

	fmt.Println(amount, "===========================")
	result, err := tx.ExecContext(
		ctx,
		withdrawBalanceQuery,
		userID,
		int64(math.Round(amount*100)),
	)
	if err != nil {
		return fmt.Errorf("withdraw balance: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("withdraw rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrInsufficientFunds
	}

	_, err = tx.ExecContext(
		ctx,
		insertWithdrawalQuery,
		userID,
		orderNumber,
		amount*100,
	)
	if err != nil {
		return fmt.Errorf("insert withdrawal: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit withdrawal: %w", err)
	}
	return nil
}
