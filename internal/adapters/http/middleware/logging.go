package middleware

import (
	"fmt"
	"net/http"
	"time"

	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

func LoggingMiddleware(logger ports.Logger) gin.HandlerFunc {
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
