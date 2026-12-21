package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWithdrawal(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name        string
		userID      int
		orderNumber string
		sum         float64
		wantResult  *Withdrawal
		wantError   error
	}{
		{
			name:        "#1 valid data",
			userID:      1,
			orderNumber: validOrderNumber,
			sum:         1.23,
			wantResult:  &Withdrawal{UserID: 1, Order: "12345678903", Sum: 1.23},
			wantError:   nil,
		},
		{
			name:        "#2 invalid order number",
			userID:      1,
			orderNumber: validOrderNumber + "43",
			sum:         1.23,
			wantResult:  nil,
			wantError:   ErrInvalidOrderNumber,
		},
		{
			name:        "#3 invalid order sum",
			userID:      1,
			orderNumber: validOrderNumber,
			sum:         -23.2,
			wantResult:  nil,
			wantError:   ErrInvalidWithdrawalSum,
		},
		{
			name:        "#4 invalid user id",
			userID:      0,
			orderNumber: validOrderNumber,
			sum:         -23.2,
			wantResult:  nil,
			wantError:   ErrInvalidUserIdentifier,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w, err := NewWithdrawal(test.userID, test.orderNumber, test.sum)
			assert.Equal(t, w, test.wantResult, "withdrawal doesn't match")
			assert.ErrorIs(t, test.wantError, err, "error value doesn't match")
		})
	}
}

func TestWithdrawalStruct(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name          string
		w             Withdrawal
		wantJSON      string
		wantJSONMatch bool
		wantError     error
	}{
		{
			name: "#1 valid input data",
			w: Withdrawal{
				ID:     1,
				UserID: 2,
				Order:  OrderNumber(validOrderNumber),
				Sum:    1.23,
			},
			wantJSON:      `{"order":"12345678903", "sum": 1.23, "processed_at": "0001-01-01T00:00:00Z"}`,
			wantJSONMatch: true,
			wantError:     nil,
		},
		{
			name: "#2 json doesnt match",
			w: Withdrawal{
				ID:     1,
				UserID: 2,
				Order:  OrderNumber(validOrderNumber),
				Sum:    1.23,
			},
			wantJSON:      `{"Order":"12345678903", "Sum": 1.23, "ProcessedAt": "0001-01-01T00:00:00Z"}`,
			wantJSONMatch: false,
			wantError:     nil,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body, _ := json.Marshal(test.w)
			var want, got any

			require.NoError(t, json.Unmarshal([]byte(test.wantJSON), &want))
			require.NoError(t, json.Unmarshal(body, &got))

			if test.wantJSONMatch {
				assert.Equal(t, want, got, "JSON responses must match")
			} else {
				assert.NotEqual(t, want, got, "JSON responses must differ")
			}
		})
	}
}
