package services

import (
	"context"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

type BalanceService struct {
	repository ports.BalanceRepository
}

func NewBalanceService(repo ports.BalanceRepository) *BalanceService {
	return &BalanceService{repository: repo}
}

func (s *BalanceService) GetBalance(ctx context.Context, userID int) (domain.Balance, error) {
	return s.repository.GetUserBalance(ctx, userID)
}

func (s *BalanceService) GetWithdrawals(ctx context.Context, userID int) ([]domain.Withdrawal, error) {
	return s.repository.GetUserWithdrawals(ctx, userID)
}
