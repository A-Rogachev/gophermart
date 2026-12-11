package main

import (
	"fmt"
	"log"

	http "github.com/A-Rogachev/gophermart/internal/adapters/http"
	"github.com/A-Rogachev/gophermart/internal/adapters/http/handler"
	"github.com/A-Rogachev/gophermart/internal/adapters/logger"
	db "github.com/A-Rogachev/gophermart/internal/adapters/repository/postgres"
	services "github.com/A-Rogachev/gophermart/internal/core/services"
	"github.com/fvbock/endless"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err.Error())
	}
	appLogger := logger.GetLogger(cfg.LogLevel)

	conn, err := db.GetConnection(cfg.DBconfig.DSN)
	if err != nil {
		appLogger.Fatal(err.Error())
	}
	defer conn.Close()
	if err := db.RunMigrations(conn); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	userRepository := db.NewUserRepository(conn)
	authService := services.NewAuthService(userRepository)
	orderRepository := db.NewOrderRepository(conn)
	orderService := services.NewOrderService(orderRepository)

	r := gin.New()
	r.Use(http.LogMiddleware(appLogger))
	r.Use(gin.Recovery())
	rg := r.Group("/api")

	publicAPI := rg.Group("/")
	protectedAPI := rg.Group("/")
	protectedAPI.Use(http.AuthMiddleware(userRepository))

	authHandler := handler.NewAuthHandler(appLogger, authService)
	orderHandler := handler.NewOrderHandler(appLogger, orderService)

	authHandler.RegisterRoutes(publicAPI)
	orderHandler.RegisterRoutes(protectedAPI)

	if err := endless.ListenAndServe(cfg.ServerAddress, r); err != nil {
		appLogger.Error(err.Error())
	}
	appLogger.Info(fmt.Sprintf("Server on %s stopped", cfg.ServerAddress))
}
