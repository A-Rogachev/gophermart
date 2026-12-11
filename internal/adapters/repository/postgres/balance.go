package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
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

type BalanceRepository struct {
	conn *sql.DB
}

func NewBalanceRepository(conn *sql.DB) *BalanceRepository {
	return &BalanceRepository{conn: conn}
}

func (r *BalanceRepository) GetUserBalance(
	ctx context.Context,
	userID int,
) (domain.Balance, error) {
	var balance domain.Balance
	err := r.conn.QueryRowContext(
		ctx,
		getUserBalance,
		userID,
	).Scan(&balance.Current, &balance.Withdrawn)

	if errors.Is(err, sql.ErrNoRows) {
		return balance, errors.New("balance not found")
	}
	if err != nil {
		return balance, fmt.Errorf("get user balance: %w", err)
	}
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

	var wds []domain.Withdrawal

	for rows.Next() {
		var wd domain.Withdrawal

		if err := rows.Scan(
			&wd.ID,
			&wd.UserID,
			&wd.Order,
			&wd.Sum,
			&wd.ProcessedAt,
		); err != nil {
			return nil, err
		}

		wds = append(wds, wd)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return wds, nil
}
