package domain

type Balance struct {
	Current   float64 `json:"current"`
	Withdrawn float64 `json:"withdrawn"`
}

type AccrualUpdate struct {
	Order   string  `json:"order" binding:"required"`
	Status  string  `json:"status" binding:"required"`
	Accrual float64 `json:"accrual"`
}
