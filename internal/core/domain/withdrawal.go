package domain

type Withdrawal struct {
	ID          int         `json:"-"`
	UserID      int         `json:"-"`
	Order       OrderNumber `json:"order"`
	Sum         float64     `json:"sum"`
	ProcessedAt string      `json:"processed_at"`
}
