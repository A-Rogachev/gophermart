package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	"github.com/A-Rogachev/gophermart/internal/core/ports"

	"github.com/gin-gonic/gin"
)

type BalanceService interface {
	GetBalance(context.Context, int) (domain.Balance, error)
	GetWithdrawals(context.Context, int) ([]domain.Withdrawal, error)
	ProcessWithdrawal(context.Context, ports.WithdrawalInput) error
}

type BalanceHandler struct {
	logger         ports.Logger
	balanceService BalanceService
}

func NewBalanceHandler(logger ports.Logger, balanceService BalanceService) *BalanceHandler {
	return &BalanceHandler{
		logger:         logger,
		balanceService: balanceService,
	}
}

func (h *BalanceHandler) RegisterRoutes(rg *gin.RouterGroup) {
	{
		rg.GET("/balance", h.getBalance)
		rg.POST("/balance/withdraw", h.doWithdrawal)
		rg.GET("/withdrawals", h.withdrawalsInfo)

	}
}

func (h *BalanceHandler) getBalance(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		h.logger.Error(domain.ErrGetCtxUserIdentifier.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	balance, err := h.balanceService.GetBalance(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error(err.Error())
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, balance)
}

func (h *BalanceHandler) withdrawalsInfo(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		h.logger.Error(domain.ErrGetCtxUserIdentifier.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	withdrawals, err := h.balanceService.GetWithdrawals(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error(err.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	if len(withdrawals) == 0 {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusOK, withdrawals)
}

type WithdrawalForm struct {
	Order string   `json:"order" binding:"required"`
	Sum   *float64 `json:"sum" binding:"required,min=0"`
}

func (h *BalanceHandler) doWithdrawal(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		h.logger.Error(domain.ErrGetCtxUserIdentifier.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	var form WithdrawalForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, getformErrors(err))
		return
	}

	newWD := ports.WithdrawalInput{UserID: userID, OrderNumber: form.Order, Sum: *form.Sum}
	err := h.balanceService.ProcessWithdrawal(c.Request.Context(), newWD)
	if err != nil {
		if errors.Is(err, domain.ErrInsufficientFunds) {
			c.Status(http.StatusPaymentRequired)
		} else if errors.Is(err, domain.ErrInvalidOrderNumber) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		} else if errors.Is(err, domain.ErrInvalidWithdrawalSum) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			h.logger.Error(err.Error())
			c.AbortWithStatus(http.StatusInternalServerError)
		}
		return
	}
	c.Status(http.StatusOK)
}
