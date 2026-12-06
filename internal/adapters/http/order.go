package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	logger string
}

func NewOrderHandler() (*OrderHandler, error) {
	return &OrderHandler{}, nil
}

func (h *OrderHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/orders")
	{
		users.GET("/:number", h.getOrderInfo)
	}
}

func (h *OrderHandler) getOrderInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": fmt.Sprint(c.Param("number"))})
}
