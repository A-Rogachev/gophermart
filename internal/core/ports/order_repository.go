package ports

import (
	"context"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
)

type OrderRepository interface {
	SaveOrder(context.Context, CreateOrderInput) error
	GetOrdersByUserID(context.Context, int) ([]domain.Order, error)
}
