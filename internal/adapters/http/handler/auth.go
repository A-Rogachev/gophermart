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
const InvalidRequestBodyMsg = "invalid request body"

type AuthService interface {
	Login(context.Context, ports.RegisterUserInput) (string, error)
	Register(context.Context, ports.RegisterUserInput) (string, error)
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
		rg.POST("register", h.Register)
		rg.POST("login", h.login)
	}
}

type UserCredentials struct {
	Login    string `json:"login" binding:"required,max=50"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) getformErrors(err error) gin.H {
	formErrors := parseValidationErrors(err)
	if len(formErrors) > 0 {
		return gin.H{"errors": formErrors}
	}
	return gin.H{"error": InvalidRequestBodyMsg}
}

func (h *AuthHandler) getAuthCookie(token string) *http.Cookie {
	cookie := http.Cookie{
		Name:     "Authorization",
		Value:    token,
		MaxAge:   CookieTokenMaxAge,
		Path:     "/",
		HttpOnly: true,
	}
	return &cookie
}

func (h *AuthHandler) Register(c *gin.Context) {
	var form UserCredentials
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, h.getformErrors(err))
		return
	}

	context := c.Request.Context()
	userIn := ports.RegisterUserInput{Login: form.Login, Password: form.Password}

	token, err := h.authService.Register(context, userIn)
	if err != nil {
		if errors.Is(err, domain.ErrLoginAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.SetCookieData(h.getAuthCookie(token))
	c.Status(http.StatusOK)
}

func (h *AuthHandler) login(c *gin.Context) {
	var form UserCredentials
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, h.getformErrors(err))
		return
	}

	token, err := h.authService.Login(
		c.Request.Context(),
		ports.RegisterUserInput{Login: form.Login, Password: form.Password},
	)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.SetCookieData(h.getAuthCookie(token))
	c.Status(http.StatusOK)
}
