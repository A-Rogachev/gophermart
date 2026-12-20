package services

// func (s *OrderService) CreateOrder(ctx context.Context, number string, userID int) error {
// 	order, err := domain.NewOrder(number, userID)
// 	if err != nil {
// 		return err
// 	}
// 	err = s.repository.SaveOrder(
// 		ctx,
// 		ports.CreateOrderInput{Number: string(order.Number), UserID: order.UserID},
// 	)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
//
//
