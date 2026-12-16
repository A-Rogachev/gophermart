package domain

import (
	"strconv"
)

type OrderNumber string

func NewOrderNumber(num string) (OrderNumber, error) {
	integerNumber, err := strconv.Atoi(num)
	if err != nil {
		return OrderNumber(""), ErrInvalidOrderNumber
	}
	if !Valid(integerNumber) {
		return OrderNumber(""), ErrInvalidOrderNumber
	}
	return OrderNumber(num), nil
}

func Valid(number int) bool {
	return (number%10+checksum(number/10))%10 == 0
}

func checksum(number int) int {
	var luhn int

	for i := 0; number > 0; i++ {
		cur := number % 10
		if i%2 == 0 { // even
			cur = cur * 2
			if cur > 9 {
				cur = cur%10 + cur/10
			}
		}
		luhn += cur
		number = number / 10
	}
	return luhn % 10
}

type AccrualUpdate struct {
	Order   string  `json:"order" binding:"required"`
	Status  string  `json:"status" binding:"required"`
	Accrual float64 `json:"accrual"`
}
