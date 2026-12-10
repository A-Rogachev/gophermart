package ports

import (
	"context"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
)

type OrderRepository interface {
	SaveOrder(context.Context, *domain.Order) error
}
