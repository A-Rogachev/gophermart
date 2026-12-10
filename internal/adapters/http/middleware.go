package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type AuthService interface {
	GetUserIDByToken(context.Context, string) (int, error)
}

func LogMiddleware(logger ports.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		statusCode := c.Writer.Status()
		message := fmt.Sprintf(
			"%d %s %s (clientIP: %s, responseSize=%d, latency: %s)",
			statusCode,
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Writer.Size(),
			time.Since(start),
		)
		if statusCode >= http.StatusBadRequest {
			logger.Error(message)
		} else {
			logger.Info(message)
		}

		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.Error(err.Error())
			}
		}
	}
}

func AuthMiddleware(auth AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("Authorization")
		if err != nil || token == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		userID, err := auth.GetUserIDByToken(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Set("user_id", userID)
		c.Next()
	}
}
