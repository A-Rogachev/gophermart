package services

// func (s *BalanceService) ProcessWithdrawal(
// 	ctx context.Context,
// 	wd ports.WithdrawalInput,
// ) error {
// 	newWd, err := domain.NewWithdrawal(wd.UserID, wd.OrderNumber, wd.Sum)
// 	if err != nil {
// 		return err
// 	}
// 	err = s.repository.ProcessWithdrawal(
// 		ctx,
// 		newWd.UserID,
// 		string(newWd.Order),
// 		newWd.Sum,
// 	)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
