package domain

import "time"

type Withdrawal struct {
	ID          int         `json:"-"`
	UserID      int         `json:"-"`
	Order       OrderNumber `json:"order"`
	Sum         float64     `json:"sum"`
	ProcessedAt time.Time   `json:"processed_at"`
}

func NewWithdrawal(userID int, order string, sum float64) (*Withdrawal, error) {
	if userID <= 0 {
		return nil, ErrInvalidUserIdentifier
	}
	orderNumber, err := NewOrderNumber(order)
	if err != nil {
		return nil, err
	}
	if sum <= 0 {
		return nil, ErrInvalidWithdrawalSum
	}
	return &Withdrawal{
		UserID: userID,
		Order:  orderNumber,
		Sum:    sum,
	}, nil
}
