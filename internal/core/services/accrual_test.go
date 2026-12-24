package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type AccrualTestLogger struct {
	errors []string
	infos  []string
	debugs []string
}

func (l *AccrualTestLogger) Info(message string) {
	l.infos = append(l.infos, message)
}

func (l *AccrualTestLogger) Error(message string) {
	l.errors = append(l.errors, message)
}

func (l *AccrualTestLogger) Debug(message string) {
	l.debugs = append(l.debugs, message)
}

func TestAccrualClientGetAccrualStatus(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name         string
		statusCode   int
		responseBody string
		retryAfter   string

		want          domain.AccrualUpdate
		wantErr       error
		wantErrText   string
		wantLogErrors int
	}{
		{
			name:         "#1 processed order",
			statusCode:   http.StatusOK,
			responseBody: `{"order":"12345678903","status":"PROCESSED","accrual":2.34}`,
			want: domain.AccrualUpdate{
				Order:   validOrderNumber,
				Status:  string(domain.OrderStatusProcessed),
				Accrual: 2.34,
			},
		},
		{
			name:         "#2 registered order becomes new",
			statusCode:   http.StatusOK,
			responseBody: `{"order":"12345678903","status":"REGISTERED","accrual":0}`,
			want: domain.AccrualUpdate{
				Order:   validOrderNumber,
				Status:  string(domain.OrderStatusNew),
				Accrual: 0,
			},
		},
		{
			name:          "#3 invalid JSON response",
			statusCode:    http.StatusOK,
			responseBody:  `{"order":`,
			wantErr:       domain.ErrIncorrectAccrualResponse,
			wantLogErrors: 1,
		},
		{
			name:       "#4 order is not registered yet",
			statusCode: http.StatusNoContent,
			wantErr:    domain.ErrOrderNotRegisteredYet,
		},
		{
			name:       "#5 accrual service internal error",
			statusCode: http.StatusInternalServerError,
			wantErr:    domain.ErrOrderNotRegisteredYet,
		},
		{
			name:          "#6 rate limit",
			statusCode:    http.StatusTooManyRequests,
			retryAfter:    "10",
			wantErrText:   "accrual rate limit: retry after",
			wantLogErrors: 0,
		},
		{
			name:        "#7 unknown status code",
			statusCode:  http.StatusBadRequest,
			wantErrText: "unknown accrual system status",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			logger := &AccrualTestLogger{}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/orders/"+validOrderNumber, r.URL.Path)

				if test.retryAfter != "" {
					w.Header().Set("Retry-After", test.retryAfter)
				}

				w.WriteHeader(test.statusCode)

				if test.responseBody != "" {
					_, err := w.Write([]byte(test.responseBody))
					require.NoError(t, err)
				}
			}))
			defer server.Close()

			client := NewAccrualClient(server.URL, nil, server.Client(), logger)
			got, err := client.GetAccrualStatus(context.Background(), validOrderNumber)

			assert.Equal(t, test.want, got)

			if test.wantErr != nil {
				assert.ErrorIs(t, err, test.wantErr)
			} else if test.wantErrText != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), test.wantErrText)
			} else {
				require.NoError(t, err)
			}

			assert.Len(t, logger.errors, test.wantLogErrors)
		})
	}
}
