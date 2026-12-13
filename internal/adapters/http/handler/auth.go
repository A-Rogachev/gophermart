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

type AuthService interface {
	Login(context.Context, ports.RegisterUserInput) (string, error)
	Register(context.Context, ports.RegisterUserInput) error
}

type AuthHandler struct {
	logger      ports.Logger
	authService AuthService
}

func NewAuthHandler(
	logger ports.Logger,
	authService AuthService,
) *AuthHandler {
	return &AuthHandler{
		logger:      logger,
		authService: authService,
	}
}

func (h *AuthHandler) RegisterRoutes(rg *gin.RouterGroup) {
	{
		rg.POST("register", h.register)
		rg.POST("login", h.login)
	}
}

type UserCredentialsForm struct {
	Login    string `form:"login" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func (h *AuthHandler) register(c *gin.Context) {
	var form UserCredentialsForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.authService.Register(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
	)
	if err != nil {
		if errors.Is(err, domain.ErrLoginAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	token, err := h.authService.Login(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
	)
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

func (h *AuthHandler) login(c *gin.Context) {
	var form UserCredentialsForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, err := h.authService.Login(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Pass: form.Password},
	)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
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
