package domain

type OrderStatus string

const (
	OrderStatusNew        OrderStatus = "NEW"
	OrderStatusProcessing OrderStatus = "PROCESSING"
	OrderStatusInvalid    OrderStatus = "INVALID"
	OrderStatusProcessed  OrderStatus = "PROCESSED"
)

type Order struct {
	Number     OrderNumber `json:"number"`
	UserID     int         `json:"user_id"`
	Status     string      `json:"status"`
	UploadedAt string      `json:"uploaded_at"`
	Accrual    float64     `json:"accrual"`
}

func NewOrder(number string, userID int) (*Order, error) {
	orderNumber, err := NewOrderNumber(number)
	if err != nil {
		return nil, err
	}
	return &Order{
		Number: orderNumber,
		UserID: userID,
		Status: string(OrderStatusNew),
	}, nil
}
