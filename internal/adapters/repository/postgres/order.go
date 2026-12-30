package repository

import (
	"context"
	"database/sql"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

const insertOrder = `
	INSERT INTO public.orders (
	    user_id,
	    number
	)
	VALUES ($1, $2)
	ON CONFLICT (NUMBER) DO NOTHING;
`

const getUserIDbyOrder = `
	SELECT user_id
	FROM public.orders
	WHERE number = $1;
`

const getOrders = `
	SELECT user_id, number, status, accrual, uploaded_at
	FROM public.orders
	WHERE user_id = $1
	ORDER BY uploaded_at DESC;
`

type OrderRepository struct {
	conn   *sql.DB
	logger ports.Logger
}

func NewOrderRepository(conn *sql.DB, logger ports.Logger) *OrderRepository {
	return &OrderRepository{conn: conn, logger: logger}
}

func (r *OrderRepository) SaveOrder(ctx context.Context, order ports.CreateOrderInput) error {
	result, err := r.conn.ExecContext(ctx, insertOrder, order.UserID, order.Number)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected > 0 { // Заказ был успешно размещен
		return nil
	}
	var orderUserID int
	err = r.conn.QueryRowContext(ctx, getUserIDbyOrder, order.Number).Scan(&orderUserID)
	if err != nil {
		return err
	}
	if orderUserID == order.UserID {
		return domain.ErrSameUserOrder
	} else {
		return domain.ErrOtherUserOrder
	}
}

func (r *OrderRepository) GetOrdersByUserID(
	ctx context.Context,
	userID int,
) ([]domain.Order, error) {
	orders := make([]domain.Order, 0)

	rows, err := r.conn.QueryContext(ctx, getOrders, userID)
	if err != nil {
		return orders, err
	}
	defer rows.Close()

	for rows.Next() {
		var order domain.Order
		var accrual *int

		if err := rows.Scan(
			&order.UserID,
			&order.Number,
			&order.Status,
			&accrual,
			&order.UploadedAt,
		); err != nil {
			return orders, err
		}
		if accrual != nil {
			order.Accrual = float64(*accrual) / 100
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return orders, err
	}

	return orders, nil
}
