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
}

func NewOrder(number string, userId int) (*Order, error) {
	orderNumber, err := NewOrderNumber(number)
	if err != nil {
		return nil, err
	}
	return &Order{
		Number: orderNumber,
		UserID: userId,
		Status: string(OrderStatusNew),
	}, nil
}
