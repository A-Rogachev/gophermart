package handler

// import (
// 	"context"
// 	"errors"
// 	"io"
// 	"net/http"

// 	"github.com/A-Rogachev/gophermart/internal/core/domain"
// 	ports "github.com/A-Rogachev/gophermart/internal/core/ports"
// 	"github.com/gin-gonic/gin"
// )

// const CookieTokenMaxAge = 300

// type UserService interface {
// 	Login(context.Context, ports.RegisterUserInput) (string, error)
// 	Register(context.Context, ports.RegisterUserInput) error
// }

// type OrderService interface {
// 	CreateOrder(context.Context, string, int) error
// }

// type UserHandler struct {
// 	logger       ports.Logger
// 	userService  UserService
// 	orderService OrderService
// }

// func NewUserHandler(
// 	logger ports.Logger,
// 	userService UserService,
// 	orderService OrderService,
// ) *UserHandler {
// 	return &UserHandler{
// 		logger:       logger,
// 		userService:  userService,
// 		orderService: orderService,
// 	}
// }

// func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
// 	{
// 		rg.POST("/orders", h.loadOrderNumber)
// 		rg.GET("/orders", h.getLoadedOrders)
// 		rg.GET("/balance", h.getBalance)
// 		rg.POST("/balance/withdraw", h.debitFunds)
// 		rg.GET("/withdrawals", h.withdrawalsInfo)

// 	}
// }

// type UserCredentialsForm struct {
// 	Login    string `form:"login" binding:"required"`
// 	Password string `form:"password" binding:"required"`
// }

// func (h *UserHandler) register(c *gin.Context) {
// 	var form UserCredentialsForm
// 	if err := c.ShouldBind(&form); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}
// 	err := h.userService.Register(
// 		c.Request.Context(),
// 		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
// 	)
// 	if err != nil {
// 		if errors.Is(domain.ErrLoginAlreadyExists, err) {
// 			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
// 		} else {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		}
// 		return
// 	}
// 	c.Status(http.StatusOK)
// }

// func (h *UserHandler) login(c *gin.Context) {
// 	var form UserCredentialsForm
// 	if err := c.ShouldBind(&form); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}
// 	token, err := h.userService.Login(
// 		c.Request.Context(),
// 		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
// 	)
// 	if err != nil {
// 		if errors.Is(domain.InvalidCredentials, err) {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
// 		} else {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		}
// 		return
// 	}
// 	cookie := http.Cookie{
// 		Name:     "Authorization",
// 		Value:    token,
// 		MaxAge:   CookieTokenMaxAge,
// 		Path:     "/",
// 		HttpOnly: true,
// 	}
// 	c.SetCookieData(&cookie)
// 	c.Status(http.StatusOK)
// }

// func (h *UserHandler) loadOrderNumber(c *gin.Context) {

// 	var bodyBytes []byte
// 	if c.Request.Body != nil {
// 		bodyBytes, _ = io.ReadAll(c.Request.Body)
// 	}

// 	value, exists := c.Get("user_id")
// 	if !exists {
// 		c.AbortWithStatus(http.StatusUnauthorized)
// 		return
// 	}
// 	userID, ok := value.(int)
// 	if !ok {
// 		c.AbortWithStatus(http.StatusInternalServerError)
// 		return
// 	}
// 	// проверить разные типы ошибок
// 	err := h.orderService.CreateOrder(c.Request.Context(), string(bodyBytes), userID)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.Status(http.StatusAccepted)
// }

// // Возможные коды ответа:

// //     200 — номер заказа уже был загружен этим пользователем;
// //     202 — новый номер заказа принят в обработку;
// //     400 — неверный формат запроса;
// //     401 — пользователь не аутентифицирован;
// //     409 — номер заказа уже был загружен другим пользователем;
// //     422 — неверный формат номера заказа;
// //     500 — внутренняя ошибка сервера.

// func (h *UserHandler) getLoadedOrders(c *gin.Context) {

// 	c.JSON(http.StatusOK, gin.H{"action": "get_loaded_orders"})
// }
// func (h *UserHandler) getBalance(c *gin.Context) {
// 	c.JSON(http.StatusOK, gin.H{"action": "get_balance"})
// }
// func (h *UserHandler) debitFunds(c *gin.Context) {
// 	c.JSON(http.StatusOK, gin.H{"action": "debit_funds"})
// }
// func (h *UserHandler) withdrawalsInfo(c *gin.Context) {
// 	c.JSON(http.StatusAccepted, gin.H{"action": "withdr_info"})
// }
