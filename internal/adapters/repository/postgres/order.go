package repository

import (
	"context"
	"database/sql"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
)

const insertOrder = `
	INSERT INTO public.orders (
	    user_id,
	    number
	)
	VALUES ($1, $2);
`

type OrderRepository struct {
	conn *sql.DB
}

func NewOrderRepository(conn *sql.DB) *OrderRepository {
	return &OrderRepository{conn: conn}
}

func (r *OrderRepository) SaveOrder(ctx context.Context, order *domain.Order) error {
	_, err := r.conn.ExecContext(ctx, insertOrder, order.UserID, order.Number)
	if err != nil {
		return err
	}
	return nil
}
