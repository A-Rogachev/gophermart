package domain

type Order struct {
	Number OrderNumber
	UserID int
}

func NewOrder(number string, userId int) (*Order, error) {
	orderNumber, err := NewOrderNumber(number)
	if err != nil {
		return nil, err
	}
	return &Order{Number: orderNumber, UserID: userId}, nil
}
