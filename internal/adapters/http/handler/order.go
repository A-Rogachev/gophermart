package handler

import (
	"context"
	"errors"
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
		rg.POST("orders", h.loadOrderNumber)
		rg.GET("orders", h.getOrders)
	}
}

func (h *OrderHandler) loadOrderNumber(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		h.logger.Error(domain.ErrGetCtxUserIdentifier.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	var bodyBytes []byte

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": InvalidRequestBodyMsg})
		return
	}

	err = h.orderService.CreateOrder(c.Request.Context(), string(bodyBytes), userID)
	if err == nil {
		c.Status(http.StatusAccepted)
		return
	}

	if errors.Is(err, domain.ErrInvalidOrderNumber) {
		c.AbortWithStatus(http.StatusUnprocessableEntity)
	} else if errors.Is(err, domain.ErrSameUserOrder) {
		c.Status(http.StatusOK)
	} else if errors.Is(err, domain.ErrOtherUserOrder) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	} else {
		h.logger.Error(err.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
	}

}

func (h *OrderHandler) getOrders(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		h.logger.Error(domain.ErrGetCtxUserIdentifier.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	orders, err := h.orderService.GetUserOrders(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error(err.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	if orders == nil {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusOK, orders)
}
