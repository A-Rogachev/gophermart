package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewOrderNumber(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name       string
		num        string
		wantResult OrderNumber
		wantError  error
	}{
		{
			name:       "#1 valid order number",
			num:        validOrderNumber,
			wantResult: OrderNumber(validOrderNumber),
			wantError:  nil,
		},
		{
			name:       "#2 invalid checksum",
			num:        "12345678904",
			wantResult: OrderNumber(""),
			wantError:  ErrInvalidOrderNumber,
		},
		{
			name:       "#3 non-numeric value",
			num:        "1234567890a",
			wantResult: OrderNumber(""),
			wantError:  ErrInvalidOrderNumber,
		},
		{
			name:       "#4 empty value",
			num:        "",
			wantResult: OrderNumber(""),
			wantError:  ErrInvalidOrderNumber,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := NewOrderNumber(test.num)
			assert.Equal(t, test.wantResult, got, "order number doesn't match")
			assert.ErrorIs(t, err, test.wantError, "error value doesn't match")
		})
	}
}

func TestValid(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name   string
		number int
		want   bool
	}{
		{
			name:   "#1 valid order number",
			number: 12345678903,
			want:   true,
		},
		{
			name:   "#2 valid luhn example",
			number: 79927398713,
			want:   true,
		},
		{
			name:   "#3 invalid checksum",
			number: 12345678904,
			want:   false,
		},
		{
			name:   "#4 invalid luhn example",
			number: 79927398710,
			want:   false,
		},
		{
			name:   "#5 zero passes luhn",
			number: 0,
			want:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, Valid(test.number))
		})
	}
}

func TestChecksum(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name   string
		number int
		want   int
	}{
		{
			name:   "#1 digits of valid order number",
			number: 1234567890,
			want:   7,
		},
		{
			name:   "#2 digits of valid luhn example",
			number: 7992739871,
			want:   7,
		},
		{
			name:   "#3 zero",
			number: 0,
			want:   0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, checksum(test.number))
		})
	}
}
