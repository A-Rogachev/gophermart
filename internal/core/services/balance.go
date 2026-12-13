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
	// TODO: баланс баллов должен обновляться в фоновой горутине
	return s.repository.GetUserBalance(ctx, userID)
}

func (s *BalanceService) GetWithdrawals(ctx context.Context, userID int) ([]domain.Withdrawal, error) {
	return s.repository.GetUserWithdrawals(ctx, userID)
}

func (s *BalanceService) ProcessWithdrawal(
	ctx context.Context,
	wd ports.WithdrawalInput,
) error {
	newWd, err := domain.NewWithdrawal(wd.UserID, wd.OrderNumber, wd.Sum)
	if err != nil {
		return err
	}
	err = s.repository.ProcessWithdrawal(
		ctx,
		newWd.UserID,
		string(newWd.Order),
		newWd.Sum,
	)
	if err != nil {
		return err
	}
	return nil
}
