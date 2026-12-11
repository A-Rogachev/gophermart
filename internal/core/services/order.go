package services

import (
	"context"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
)

type OrderService struct {
	repository ports.OrderRepository
}

func NewOrderService(repo ports.OrderRepository) *OrderService {
	return &OrderService{repository: repo}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	number string,
	userId int,
) error {
	order, err := domain.NewOrder(number, userId)
	if err != nil {
		return domain.InvalidOrderNumber
	}
	if err = s.repository.SaveOrder(ctx, ports.CreateOrderInput{
		Number: string(order.Number), UserID: order.UserID,
	}); err != nil {
		return err
	}
	return nil
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID int) ([]domain.Order, error) {
	orders, err := s.repository.GetOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return orders, nil
}
