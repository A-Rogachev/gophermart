package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/A-Rogachev/gophermart/internal/core/domain"
	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

const CookieTokenMaxAge = 300

type UserService interface {
	Login(context.Context, ports.RegisterUserInput) (string, error)
	Register(context.Context, ports.RegisterUserInput) error
}

type UserHandler struct {
	logger  ports.Logger
	service UserService
}

func NewUserHandler(
	logger ports.Logger,
	service UserService,
) *UserHandler {
	return &UserHandler{
		logger:  logger,
		service: service,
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

type UserCredentialsForm struct {
	Login    string `form:"login" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func (h *UserHandler) register(c *gin.Context) {
	var form UserCredentialsForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.Register(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
	)
	if err != nil {
		if errors.Is(domain.ErrLoginAlreadyExists, err) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"action": "register_user"})
}

func (h *UserHandler) login(c *gin.Context) {
	var form UserCredentialsForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.service.Login(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
	)
	if err != nil {
		if errors.Is(domain.InvalidCredentials, err) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	cookie := http.Cookie{
		Name:     "Authorization",
		Value:    token,
		MaxAge:   CookieTokenMaxAge,
		Path:     "/",
		HttpOnly: true,
	}
	c.SetCookieData(&cookie)
	c.Status(http.StatusOK)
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
