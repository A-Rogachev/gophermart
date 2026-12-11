package handler

import (
	"context"
	"net/http"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type BalanceService interface {
	GetBalance(context.Context, int) (domain.Balance, error)
}

type BalanceHandler struct {
	logger         ports.Logger
	balanceService BalanceService
}

func NewBalanceHandler(
	logger ports.Logger,
	balanceService BalanceService,
) *BalanceHandler {
	return &BalanceHandler{
		logger:         logger,
		balanceService: balanceService,
	}
}

func (h *BalanceHandler) RegisterRoutes(rg *gin.RouterGroup) {
	{
		rg.GET("/balance", h.getBalance)
		rg.POST("/balance/withdraw", h.debitFunds)
		rg.GET("/withdrawals", h.withdrawalsInfo)

	}
}

func (h *BalanceHandler) getBalance(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	balance, err := h.balanceService.GetBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusOK, balance)
}

func (h *BalanceHandler) debitFunds(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "debit_funds"})
}
func (h *BalanceHandler) withdrawalsInfo(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{"action": "withdr_info"})
}
