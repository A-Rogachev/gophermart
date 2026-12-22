package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

const ordersURI = "/api/user/orders"

type MockOrderService struct {
	err         error
	orders      []domain.Order
	callsAmount int
}

func (m *MockOrderService) GetUserOrders(ctx context.Context, userID int) ([]domain.Order, error) {
	m.callsAmount++
	return m.orders, m.err
}

func (m *MockOrderService) CreateOrder(context.Context, string, int) error {
	m.callsAmount++
	return m.err
}

func newOrderTestRouter(service OrderService, logger ports.Logger, userID int) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()

	// в контекст добавляется id авторизованного пользователя
	if userID == loggedUserID {
		r.Use(func(c *gin.Context) {
			c.Set("user_id", userID)
			c.Next()
		})
	}

	NewOrderHandler(logger, service).RegisterRoutes(r.Group("/api/user"))
	return r
}

func TestOrderHandlerGetOrders(t *testing.T) {

	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name       string
		userID     int
		orders     []domain.Order
		serviceErr error

		wantStatus int
		wantBody   string
		wantCalled bool
	}{
		{
			name:       "#1 success no orders",
			userID:     loggedUserID,
			wantStatus: http.StatusNoContent,
			wantCalled: true,
		},
		{
			name:       "#2 service error",
			userID:     loggedUserID,
			serviceErr: errors.New("service error"),
			wantStatus: http.StatusInternalServerError,
			wantCalled: true,
		},
		{
			name:       "#3 user not logged",
			userID:     0,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "#2 success with orders",
			userID:     loggedUserID,
			orders:     []domain.Order{{Number: "12345678903", UserID: loggedUserID, Status: "NEW"}},
			wantStatus: http.StatusOK,
			wantBody: fmt.Sprintf(
				`[{"number":"%s","user_id":%d,"status":"NEW","uploaded_at":"","accrual":0}]`,
				validOrderNumber,
				loggedUserID,
			),
			wantCalled: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &MockOrderService{orders: test.orders, err: test.serviceErr}
			logger := &MockLogger{}
			router := newOrderTestRouter(service, logger, test.userID)

			req := httptest.NewRequest(http.MethodGet, ordersURI, nil)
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

type errorBody struct {
	err error
}

func (b errorBody) Read([]byte) (int, error) {
	return 0, b.err
}

func (b errorBody) Close() error {
	return nil
}

func TestOrderHandlerLoadOrder(t *testing.T) {

	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name       string
		userID     int
		serviceErr error
		reqBodyErr bool

		wantStatus int
		wantCalled bool
	}{
		{
			name:       "#1 user not logged",
			userID:     0,
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "#2 invalid request body",
			userID:     loggedUserID,
			wantStatus: http.StatusBadRequest,
			reqBodyErr: true,
		},
		{
			name:       "#3 order accepted",
			userID:     loggedUserID,
			wantStatus: http.StatusAccepted,
			wantCalled: true,
		},
		{
			name:       "#4 invalid order number",
			userID:     loggedUserID,
			serviceErr: domain.ErrInvalidOrderNumber,
			wantStatus: http.StatusUnprocessableEntity,
			wantCalled: true,
		},
		{
			name:       "#5 order already loaded same user",
			userID:     loggedUserID,
			serviceErr: domain.ErrSameUserOrder,
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
		{
			name:       "#6 order already loaded another user",
			userID:     loggedUserID,
			serviceErr: domain.ErrOtherUserOrder,
			wantStatus: http.StatusConflict,
			wantCalled: true,
		},
		{
			name:       "#7 unexpected server error",
			userID:     loggedUserID,
			serviceErr: errors.New("some unexpected error"),
			wantStatus: http.StatusInternalServerError,
			wantCalled: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &MockOrderService{err: test.serviceErr}
			logger := &MockLogger{}
			router := newOrderTestRouter(service, logger, test.userID)

			req := httptest.NewRequest(http.MethodPost, ordersURI, bytes.NewBufferString(""))
			req.Header.Set("Content-Type", "text/plain")
			if test.reqBodyErr {
				req.Body = errorBody{err: io.ErrUnexpectedEOF}
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, test.wantStatus, resp.StatusCode, "status code doesn't match")
			assert.Equal(t, test.wantCalled, service.callsAmount == 1, "service call count")

		})
	}
}
