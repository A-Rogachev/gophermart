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
