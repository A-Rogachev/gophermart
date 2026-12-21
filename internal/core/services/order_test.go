package services

import (
	"context"
	"errors"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/stretchr/testify/assert"
)

type MockOrderRepository struct {
	orders        []domain.Order
	err           error
	requestedUser int
}

func (r *MockOrderRepository) SaveOrder(ctx context.Context, order ports.CreateOrderInput) error {
	if order.UserID == validUserID {
		return nil
	}
	return errors.New("order repository error")
}

func (r *MockOrderRepository) GetOrdersByUserID(_ context.Context, userID int) ([]domain.Order, error) {
	r.requestedUser = userID
	return r.orders, r.err
}
func TestServiceCreateOrder(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	service := NewOrderService(&MockOrderRepository{})
	ctx := context.Background()

	tests := []struct {
		name        string
		userID      int
		orderNumber string
		wantErr     bool
	}{
		{
			name:        "#1 no error valid data",
			userID:      validUserID,
			orderNumber: validOrderNumber,
			wantErr:     false,
		},
		{
			name:        "#2 incorrect userID",
			userID:      validUserID + 1,
			orderNumber: validOrderNumber,
			wantErr:     true,
		},
		{
			name:        "#3 incorrect orderNumber",
			userID:      validUserID,
			orderNumber: validOrderNumber + "12",
			wantErr:     true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := service.CreateOrder(ctx, test.orderNumber, test.userID)
			assert.Equal(t, err != nil, test.wantErr, "service returns unexpected result")
		})
	}
}

func TestServiceGetUserOrders(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	orders := []domain.Order{
		{
			Number: validOrderNumber,
			UserID: validUserID,
			Status: string(domain.OrderStatusNew),
		},
	}

	tests := []struct {
		name    string
		repo    *MockOrderRepository
		userID  int
		want    []domain.Order
		wantErr bool
	}{
		{
			name:   "#1 success orders returned",
			repo:   &MockOrderRepository{orders: orders},
			userID: validUserID,
			want:   orders,
		},
		{
			name:   "#2 empty result is nil",
			repo:   &MockOrderRepository{orders: nil},
			userID: validUserID,
			want:   nil,
		},
		{
			name:    "#3 repository error",
			repo:    &MockOrderRepository{err: errors.New("db error")},
			userID:  validUserID,
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := NewOrderService(test.repo)

			got, err := service.GetUserOrders(context.Background(), test.userID)

			assert.Equal(t, test.wantErr, err != nil)
			assert.Equal(t, test.want, got)
			assert.Equal(t, test.userID, test.repo.requestedUser, "userID must be forwarded to repository")
		})
	}
}
