package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOrder(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		number     string
		userID     int
		wantResult *Order
		wantError  error
	}{
		{
			userID:     1,
			number:     validOrderNumber,
			wantResult: &Order{UserID: 1, Number: validOrderNumber, Status: string(OrderStatusNew)},
			wantError:  nil,
		},
		{
			userID:     1,
			number:     validOrderNumber + "43",
			wantResult: nil,
			wantError:  ErrInvalidOrderNumber,
		},
	}
	for _, test := range tests {
		w, err := NewOrder(test.number, test.userID)
		assert.Equal(t, w, test.wantResult, "order doesn't match")
		assert.ErrorIs(t, test.wantError, err, "error doesn't match")
	}
}
