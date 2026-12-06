package main

import (
	"fmt"
	"log"
	"os"

	http "github.com/A-Rogachev/gophermart/internal/adapters/http"
	"github.com/A-Rogachev/gophermart/internal/adapters/http/handler"
	"github.com/A-Rogachev/gophermart/internal/adapters/logger"
	services "github.com/A-Rogachev/gophermart/internal/core/services"
	"github.com/fvbock/endless"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err.Error())
	}

	r := gin.New()

	appLogger := logger.GetLogger(cfg.LogLevel)
	r.Use(http.LogMiddleware(appLogger))
	r.Use(gin.Recovery())

	rg := r.Group("/api/")

	userService, err := services.NewUserService("hello")
	if err != nil {
		appLogger.Error(err.Error())
		os.Exit(0)
	}
	userHandler := handler.NewUserHandler(appLogger, userService)
	orderHandler := handler.NewOrderHandler(appLogger)

	userHandler.RegisterRoutes(rg)
	orderHandler.RegisterRoutes(rg)

	if err := endless.ListenAndServe(cfg.ServerAddress, r); err != nil {
		appLogger.Error(err.Error())
	}
	appLogger.Info(fmt.Sprintf("Server on %s stopped", cfg.ServerAddress))
	os.Exit(0)
}
