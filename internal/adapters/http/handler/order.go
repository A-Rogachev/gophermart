package handler

import (
	"fmt"
	"net/http"

	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	logger ports.Logger
}

func NewOrderHandler(logger ports.Logger) *OrderHandler {
	return &OrderHandler{
		logger: logger,
	}
}

func (h *OrderHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/orders")
	{
		users.GET("/:number", h.getOrderInfo)
	}
}

func (h *OrderHandler) getOrderInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": fmt.Sprint(c.Param("number"))})
	// c.JSON(http.StatusInternalServerError, gin.H{
	// 	"success": false,
	// 	"message": "error",
	// })
}
