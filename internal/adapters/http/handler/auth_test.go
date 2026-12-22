package handler

import (
	"bytes"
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
	"github.com/stretchr/testify/require"
)

type MockAuthService struct {
	token       string
	err         error
	got         ports.RegisterUserInput
	callsAmount int
}

func (m *MockAuthService) Register(_ context.Context, in ports.RegisterUserInput) (string, error) {
	return m.reply(in)
}

func (m *MockAuthService) Login(_ context.Context, in ports.RegisterUserInput) (string, error) {
	return m.reply(in)
}

func (m *MockAuthService) reply(in ports.RegisterUserInput) (string, error) {
	m.callsAmount++
	m.got = in
	return m.token, m.err
}

type MockLogger struct {
	errors []string
}

func (l *MockLogger) Info(string)  {}
func (l *MockLogger) Debug(string) {}
func (l *MockLogger) Error(msg string) {
	l.errors = append(l.errors, msg)
}

func newAuthTestRouter(service AuthService, logger ports.Logger) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewAuthHandler(logger, service).RegisterRoutes(r.Group("/api/user"))
	return r
}

func postJSON(router http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func assertAuthCookie(t *testing.T, resp *http.Response, wantToken string) {
	t.Helper()
	cookies := resp.Cookies()
	require.Len(t, cookies, 1)
	cookie := cookies[0]
	assert.Equal(t, "Authorization", cookie.Name)
	assert.Equal(t, wantToken, cookie.Value)
	assert.Equal(t, CookieTokenMaxAge, cookie.MaxAge)
	assert.Equal(t, "/", cookie.Path)
	assert.True(t, cookie.HttpOnly)
}

func TestAuthHandlerRegister(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		serviceToken string
		serviceErr   error

		wantStatus    int
		wantBody      string
		wantCookie    bool
		wantCalled    bool
		wantInput     ports.RegisterUserInput
		wantLoggedErr bool
	}{
		{
			name:         "#1 success",
			body:         `{"login":"gopher","password":"secret"}`,
			serviceToken: "token-123",
			serviceErr:   nil,
			wantStatus:   http.StatusOK,
			wantCookie:   true,
			wantCalled:   true,
			wantInput:    ports.RegisterUserInput{Login: "gopher", Password: "secret"},
		},
		{
			name:       "#2 incorrect json body",
			body:       `{"login":"gopher"`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid request body"}`,
		},
		{
			name:       "#3 required fields missing",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"errors":[{"field":"Login","message":"field is required"},{"field":"Password","message":"field is required"}]}`,
		},
		{
			name:       "#4 login too long",
			body:       fmt.Sprintf(`{"login":"%s","password":"secret"}`, strings.Repeat("a", 51)),
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"errors":[{"field":"Login","message":"value is too long"}]}`,
		},
		{
			name:       "#5 login already exists",
			body:       `{"login":"gopher","password":"secret"}`,
			serviceErr: domain.ErrLoginAlreadyExists,
			wantStatus: http.StatusConflict,
			wantBody:   `{"error":"user with this login already exists"}`,
			wantCalled: true,
			wantInput:  ports.RegisterUserInput{Login: "gopher", Password: "secret"},
		},
		{
			name:          "#6 unexpected service error",
			body:          `{"login":"gopher","password":"secret"}`,
			serviceErr:    errors.New("db is down"),
			wantStatus:    http.StatusInternalServerError,
			wantCalled:    true,
			wantInput:     ports.RegisterUserInput{Login: "gopher", Password: "secret"},
			wantLoggedErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := &MockAuthService{token: test.serviceToken, err: test.serviceErr}
			logger := &MockLogger{}
			router := newAuthTestRouter(svc, logger)

			w := postJSON(router, "/api/user/register", test.body)
			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, test.wantStatus, resp.StatusCode)

			if test.wantBody == "" {
				assert.Empty(t, w.Body.String())
			} else {
				assert.JSONEq(t, test.wantBody, w.Body.String())
			}

			if test.wantCookie {
				assertAuthCookie(t, resp, test.serviceToken)
			} else {
				assert.Empty(t, resp.Cookies())
			}

			assert.Equal(t, test.wantCalled, svc.callsAmount == 1, "service call count")
			if test.wantCalled {
				assert.Equal(t, test.wantInput, svc.got, "service input")
			}

			if test.wantLoggedErr {
				assert.Equal(t, test.serviceErr.Error(), logger.errors[0])
			} else {
				assert.Empty(t, logger.errors)
			}
		})
	}
}

func TestAuthHandlerLogin(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		serviceToken string
		serviceErr   error

		wantStatus    int
		wantBody      string
		wantCookie    bool
		wantCalled    bool
		wantInput     ports.RegisterUserInput
		wantLoggedErr bool
	}{
		{
			name:         "#1 success",
			body:         `{"login":"gopher","password":"secret"}`,
			serviceToken: "token-456",
			wantStatus:   http.StatusOK,
			wantCookie:   true,
			wantCalled:   true,
			wantInput:    ports.RegisterUserInput{Login: "gopher", Password: "secret"},
		},
		{
			name:       "#2 incorrect json body",
			body:       `not-a-json`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid request body"}`,
		},
		{
			name:       "#3 required fields missing",
			body:       `{"login":""}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"errors":[{"field":"Login","message":"field is required"},{"field":"Password","message":"field is required"}]}`,
		},
		{
			name:       "#4 invalid credentials",
			body:       `{"login":"gopher","password":"wrong"}`,
			serviceErr: domain.ErrInvalidCredentials,
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"error":"invalid credentials"}`,
			wantCalled: true,
			wantInput:  ports.RegisterUserInput{Login: "gopher", Password: "wrong"},
		},
		{
			name:          "#5 unexpected service error",
			body:          `{"login":"gopher","password":"secret"}`,
			serviceErr:    errors.New("db is down"),
			wantStatus:    http.StatusInternalServerError,
			wantCalled:    true,
			wantInput:     ports.RegisterUserInput{Login: "gopher", Password: "secret"},
			wantLoggedErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc := &MockAuthService{token: test.serviceToken, err: test.serviceErr}
			logger := &MockLogger{}
			router := newAuthTestRouter(svc, logger)

			w := postJSON(router, "/api/user/login", test.body)
			resp := w.Result()
			defer resp.Body.Close()

			assert.Equal(t, test.wantStatus, resp.StatusCode)

			if test.wantBody == "" {
				assert.Empty(t, w.Body.String())
			} else {
				assert.JSONEq(t, test.wantBody, w.Body.String())
			}

			if test.wantCookie {
				assertAuthCookie(t, resp, test.serviceToken)
			} else {
				assert.Empty(t, resp.Cookies())
			}

			assert.Equal(t, test.wantCalled, svc.callsAmount == 1, "service call count")
			if test.wantCalled {
				assert.Equal(t, test.wantInput, svc.got, "service input")
			}

			if test.wantLoggedErr {
				require.Len(t, logger.errors, 1)
				assert.Equal(t, test.serviceErr.Error(), logger.errors[0])
			} else {
				assert.Empty(t, logger.errors)
			}
		})
	}
}
