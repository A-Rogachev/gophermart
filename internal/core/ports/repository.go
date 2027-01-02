package ports

import (
	"context"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
)

type OrderRepository interface {
	SaveOrder(context.Context, CreateOrderInput) error
	GetOrdersByUserID(context.Context, int) ([]domain.Order, error)
}

type AuthRepository interface {
	RegisterAndAuthenticate(context.Context, string, string, string) error
	FindByLogin(context.Context, string) (LoginUserOutput, error)
	UpsertToken(context.Context, int, string) error
	GetUserIDByToken(context.Context, string) (int, error)
}

type BalanceRepository interface {
	GetUserBalance(context.Context, int) (domain.Balance, error)
	GetUserWithdrawals(context.Context, int) ([]domain.Withdrawal, error)
	ProcessWithdrawal(context.Context, int, string, float64) error
}
