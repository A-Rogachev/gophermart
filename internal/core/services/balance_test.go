package services

import (
	"context"
	"errors"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/stretchr/testify/assert"
)

type MockBalanceRepository struct{}

func (r *MockBalanceRepository) ProcessWithdrawal(
	ctx context.Context,
	userID int,
	orderNumber string,
	wdSum float64,
) error {
	if userID == validUserID {
		return nil
	} else {
		return errors.New("some error")
	}
}

func (r *MockBalanceRepository) GetUserBalance(context.Context, int) (domain.Balance, error) {
	return domain.Balance{}, nil
}
func (r *MockBalanceRepository) GetUserWithdrawals(context.Context, int) ([]domain.Withdrawal, error) {
	return nil, nil
}

func TestServiceProcessWithdrawal(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	service := NewBalanceService(&MockBalanceRepository{})
	ctx := context.Background()
	orderSum := float64(1.23)

	tests := []struct {
		name    string
		args    ports.WithdrawalInput
		wantErr bool
	}{
		{
			name: "#1 no error valid data",
			args: ports.WithdrawalInput{
				UserID:      validUserID,
				OrderNumber: validOrderNumber,
				Sum:         orderSum,
			},
			wantErr: false,
		},
		{
			name: "#2 incorrect userID",
			args: ports.WithdrawalInput{
				UserID:      validUserID + 1,
				OrderNumber: validOrderNumber,
				Sum:         orderSum,
			},
			wantErr: true,
		},
		{
			name: "#3 incorrect orderNumber",
			args: ports.WithdrawalInput{
				UserID:      validUserID,
				OrderNumber: validOrderNumber + "12",
				Sum:         orderSum,
			},
			wantErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := service.ProcessWithdrawal(ctx, test.args)
			assert.Equal(t, err != nil, test.wantErr, "service returns unexpected result")
		})
	}
}
