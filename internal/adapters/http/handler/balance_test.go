package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type MockBalanceService struct {
	err         error
	balance     domain.Balance
	wds         []domain.Withdrawal
	callsAmount int
	withdrawal  ports.WithdrawalInput
}

func (m *MockBalanceService) GetBalance(ctx context.Context, userID int) (domain.Balance, error) {
	m.callsAmount++
	return m.balance, m.err
}
func (m *MockBalanceService) GetWithdrawals(ctx context.Context, userID int) ([]domain.Withdrawal, error) {
	m.callsAmount++
	return m.wds, m.err
}
func (m *MockBalanceService) ProcessWithdrawal(ctx context.Context, wd ports.WithdrawalInput) error {
	m.callsAmount++
	m.withdrawal = wd
	return m.err
}

func newBalanceTestRouter(service BalanceService, logger ports.Logger, userID int) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()

	// в контекст добавляется id авторизованного пользователя
	if userID == loggedUserID {
		r.Use(func(c *gin.Context) {
			c.Set("user_id", userID)
			c.Next()
		})
	}

	NewBalanceHandler(logger, service).RegisterRoutes(r.Group("/api/user"))
	return r
}

func TestBalanceHandlerGetBalance(t *testing.T) {

	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name       string
		userID     int
		balance    domain.Balance
		serviceErr error

		wantStatus int
		wantBody   string
		wantCalled bool
	}{
		{
			name:       "#1 service error",
			userID:     loggedUserID,
			serviceErr: errors.New("service error"),
			wantStatus: http.StatusInternalServerError,
			wantCalled: true,
		},
		{
			name:       "#2 user not logged",
			userID:     0,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "#3 success response",
			userID:     loggedUserID,
			balance:    domain.Balance{Current: 1.23, Withdrawn: 2.34},
			wantStatus: http.StatusOK,
			wantBody:   fmt.Sprintf(`{"current":%f,"withdrawn":%f}`, 1.23, 2.34),
			wantCalled: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &MockBalanceService{balance: test.balance, err: test.serviceErr}
			router := newBalanceTestRouter(service, &MockLogger{}, test.userID)

			req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, test.wantStatus, resp.StatusCode, "status code doesn't match")
			assert.Equal(t, test.wantCalled, service.callsAmount == 1, "service call count")

			if test.wantBody == "" {
				assert.Empty(t, w.Body.String())
			} else {
				assert.JSONEq(t, test.wantBody, w.Body.String(), "response body doesn't match")
			}

		})
	}
}

func TestBalanceHandlerWithdrawalsInfo(t *testing.T) {

	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name       string
		userID     int
		wds        []domain.Withdrawal
		serviceErr error

		wantStatus int
		wantBody   string
		wantCalled bool
	}{
		{
			name:       "#1 service error",
			userID:     loggedUserID,
			serviceErr: errors.New("service error"),
			wantStatus: http.StatusBadRequest,
			wantCalled: true,
			wantBody:   `{"error":"service error"}`,
		},
		{
			name:       "#2 user not logged",
			userID:     0,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "#3 no withdrawals",
			userID:     loggedUserID,
			wantStatus: http.StatusNoContent,
			wantCalled: true,
		},
		{
			name:       "#4 success withdrawals info",
			userID:     loggedUserID,
			wds:        []domain.Withdrawal{{Order: validOrderNumber, Sum: 2.34}},
			wantStatus: http.StatusOK,
			wantBody: fmt.Sprintf(
				`[{"order":"%s","sum":%f,"processed_at":"0001-01-01T00:00:00Z"}]`,
				validOrderNumber,
				2.34,
			),
			wantCalled: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &MockBalanceService{wds: test.wds, err: test.serviceErr}
			router := newBalanceTestRouter(service, &MockLogger{}, test.userID)

			req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, test.wantStatus, resp.StatusCode, "status code doesn't match")
			assert.Equal(t, test.wantCalled, service.callsAmount == 1, "service call count")

			if test.wantBody == "" {
				assert.Empty(t, w.Body.String())
			} else {
				assert.JSONEq(t, test.wantBody, w.Body.String(), "response body doesn't match")
			}

		})
	}
}

func TestBalanceHandlerDoWithdrawal(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	const uri = "/api/user/balance/withdraw"

	tests := []struct {
		name       string
		userID     int
		body       string
		serviceErr error

		wantStatus int
		wantBody   string
		wantCalled bool
		wantInput  ports.WithdrawalInput
	}{
		{
			name:       "#1 successful withdrawal",
			userID:     loggedUserID,
			body:       `{"order":"12345678903","sum":2.34}`,
			wantStatus: http.StatusOK,
			wantCalled: true,
			wantInput: ports.WithdrawalInput{
				UserID:      loggedUserID,
				OrderNumber: validOrderNumber,
				Sum:         2.34,
			},
		},
		{
			name:       "#2 user not logged",
			userID:     0,
			body:       `{"order":"12345678903","sum":2.34}`,
			wantStatus: http.StatusInternalServerError,
			wantCalled: false,
		},
		{
			name:       "#3 incorrect JSON body",
			userID:     loggedUserID,
			body:       `{"order":`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid request body"}`,
			wantCalled: false,
		},
		{
			name:       "#4 required fields are missing",
			userID:     loggedUserID,
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantBody: `{
				"errors": [
					{"field":"Order","message":"field is required"},
					{"field":"Sum","message":"field is required"}
				]
			}`,
			wantCalled: false,
		},
		{
			name:       "#5 insufficient funds",
			userID:     loggedUserID,
			body:       `{"order":"12345678903","sum":2.34}`,
			serviceErr: domain.ErrInsufficientFunds,
			wantStatus: http.StatusPaymentRequired,
			wantCalled: true,
			wantInput: ports.WithdrawalInput{
				UserID:      loggedUserID,
				OrderNumber: validOrderNumber,
				Sum:         2.34,
			},
		},
		{
			name:       "#6 invalid order number",
			userID:     loggedUserID,
			body:       `{"order":"123","sum":2.34}`,
			serviceErr: domain.ErrInvalidOrderNumber,
			wantStatus: http.StatusUnprocessableEntity,
			wantBody:   `{"error":"invalid order number"}`,
			wantCalled: true,
			wantInput: ports.WithdrawalInput{
				UserID:      loggedUserID,
				OrderNumber: "123",
				Sum:         2.34,
			},
		},
		{
			name:       "#7 unexpected service error",
			userID:     loggedUserID,
			body:       `{"order":"12345678903","sum":2.34}`,
			serviceErr: errors.New("database error"),
			wantStatus: http.StatusInternalServerError,
			wantCalled: true,
			wantInput: ports.WithdrawalInput{
				UserID:      loggedUserID,
				OrderNumber: validOrderNumber,
				Sum:         2.34,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &MockBalanceService{err: test.serviceErr}
			router := newBalanceTestRouter(service, &MockLogger{}, test.userID)

			req := httptest.NewRequest(http.MethodPost, uri, strings.NewReader(test.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, test.wantStatus, resp.StatusCode)
			assert.Equal(t, test.wantCalled, service.callsAmount == 1, "service call count doesn't match")

			if test.wantBody == "" {
				assert.Empty(t, w.Body.String())
			} else {
				assert.JSONEq(t, test.wantBody, w.Body.String())
			}

			if test.wantCalled {
				assert.Equal(t, test.wantInput, service.withdrawal)
			}
		})
	}
}
