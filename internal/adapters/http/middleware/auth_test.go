package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

const (
	correctToken   = "correct_token"
	incorrectToken = "incorrect_token"
)

type MockAuthService struct{}

func (s MockAuthService) GetUserIDByToken(
	ctx context.Context,
	token string,
) (int, error) {
	if token == correctToken {
		return 1, nil
	} else {
		return 0, errors.New("user not found")
	}
}

func TestAuthMiddleware(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	correctCookieKey := "Authorization"
	incorrectCookieKey := "Authentification"
	URI := "/protected"
	cookieMaxAge := 300

	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(AuthMiddleware(MockAuthService{})) // your middleware

	router.GET(URI, func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	tests := []struct {
		name   string
		cookie http.Cookie
		status int
	}{
		{
			name: "#1 incorrect cookie auth key",
			cookie: http.Cookie{
				Name:     incorrectCookieKey,
				Value:    correctToken,
				MaxAge:   cookieMaxAge,
				Path:     "/",
				HttpOnly: true,
			},
			status: http.StatusUnauthorized,
		},
		{
			name: "#2 incorrect token",
			cookie: http.Cookie{
				Name:     correctCookieKey,
				Value:    incorrectToken,
				MaxAge:   cookieMaxAge,
				Path:     "/",
				HttpOnly: true,
			},
			status: http.StatusUnauthorized,
		},
		{
			name: "#3 valid key and token",
			cookie: http.Cookie{
				Name:     correctCookieKey,
				Value:    correctToken,
				MaxAge:   10,
				Path:     "/",
				HttpOnly: true,
			},
			status: http.StatusOK,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			req, _ := http.NewRequest("GET", URI, nil)
			req.AddCookie(&test.cookie)

			router.ServeHTTP(w, req)
			assert.Equal(t, test.status, w.Code, "status code doesn't match")
		})
	}
}
