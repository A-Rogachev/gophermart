package handler

import (
	"context"
	"fmt"
	"net/http"

	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type UserService interface {
	Login(string, string) (string, error)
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

type RegisterForm struct {
	Login    string `form:"login" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func (h *UserHandler) register(c *gin.Context) {
	var form RegisterForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.Register(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
	)
	if err != nil { // проверить на тип ошибки
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"action": "register_user"})
}

type LoginForm struct {
	Login    string `form:"login" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func (h *UserHandler) login(c *gin.Context) {
	var form LoginForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.service.Login(form.Login, form.Password)
	if err != nil {
		h.logger.Error(err.Error())
	}
	fmt.Println(token)
	// 200 — пользователь успешно аутентифицирован;
	// 400 — неверный формат запроса;
	// 401 — неверная пара логин/пароль;
	// 500 — внутренняя ошибка сервера.

	c.JSON(http.StatusOK, gin.H{"status": "logged in"})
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
