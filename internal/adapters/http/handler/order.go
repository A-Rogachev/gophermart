package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type OrderService interface {
	CreateOrder(context.Context, string, int) error
	GetUserOrders(context.Context, int) ([]domain.Order, error)
}

type OrderHandler struct {
	logger       ports.Logger
	orderService OrderService
}

func NewOrderHandler(
	logger ports.Logger,
	orderService OrderService,
) *OrderHandler {
	return &OrderHandler{
		logger:       logger,
		orderService: orderService,
	}
}

func (h *OrderHandler) RegisterRoutes(rg *gin.RouterGroup) {
	{
		rg.POST("user/orders", h.loadOrder)
		rg.GET("user/orders", h.getOrders)
		rg.GET("/balance", h.getBalance)
		// rg.POST("/balance/withdraw", h.debitFunds)
		// rg.GET("/withdrawals", h.withdrawalsInfo)

	}
}

func (h *OrderHandler) loadOrder(c *gin.Context) {

	var bodyBytes []byte
	if c.Request.Body != nil {
		bodyBytes, _ = io.ReadAll(c.Request.Body)
	}

	value, exists := c.Get("user_id")
	if !exists {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	userID, ok := value.(int)
	if !ok {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	// проверить разные типы ошибок
	err := h.orderService.CreateOrder(c.Request.Context(), string(bodyBytes), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}

func (h *OrderHandler) getOrders(c *gin.Context) {
	value, exists := c.Get("user_id")
	if !exists {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	userID, ok := value.(int)
	if !ok {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	userOrders, err := h.orderService.GetUserOrders(c.Request.Context(), userID)
	if err != nil {
		fmt.Println(err)
	}
	// проверить на различные типы ошибок
	c.JSON(http.StatusOK, userOrders)
}

func (h *OrderHandler) getBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "get_balance"})
}

// func (h *UserHandler) debitFunds(c *gin.Context) {
// 	c.JSON(http.StatusOK, gin.H{"action": "debit_funds"})
// }
// func (h *UserHandler) withdrawalsInfo(c *gin.Context) {
// 	c.JSON(http.StatusAccepted, gin.H{"action": "withdr_info"})
// }
