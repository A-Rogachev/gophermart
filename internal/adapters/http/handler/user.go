package handler

import (
	"net/http"

	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	logger ports.Logger
}

func NewUserHandler(logger ports.Logger) *UserHandler {
	return &UserHandler{
		logger: logger,
	}
}

func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/user")
	{
		users.POST("/register", h.register)
		users.POST("/login", h.login)
		users.POST("/orders", h.loadOrderNumber)
		users.GET("/orders", h.getLoadedOrders)
		users.GET("/balance", h.getBalance)
		users.POST("/balance/withdraw", h.debitFunds)
		users.GET("/withdrawals", h.withdrawalsInfo)

	}
}

func (h *UserHandler) register(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "register_user"})
}
func (h *UserHandler) login(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"action": "login_user"})
}
func (h *UserHandler) loadOrderNumber(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "load_order_number"})
}
func (h *UserHandler) getLoadedOrders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "get_loaded_orders"})
}
func (h *UserHandler) getBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "get_balance"})
}
func (h *UserHandler) debitFunds(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "debit_funds"})
}
func (h *UserHandler) withdrawalsInfo(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{"action": "withdr_info"})
}
