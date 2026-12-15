package main

import (
	"fmt"
	"log"

	"github.com/A-Rogachev/gophermart/internal/adapters/http/handler"
	mw "github.com/A-Rogachev/gophermart/internal/adapters/http/middleware"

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

	authRepo := db.NewAuthRepository(conn)

	r := gin.New()
	r.Use(mw.GzipMiddleware(appLogger))
	r.Use(mw.LoggingMiddleware(appLogger))
	r.Use(gin.Recovery())

	rg := r.Group("/api/user")

	publicAPI, protectedAPI := rg.Group("/"), rg.Group("/")
	protectedAPI.Use(mw.AuthMiddleware(authRepo))

	// Создание хендлеров для обработки запросов
	authHandler := handler.NewAuthHandler(
		appLogger,
		services.NewAuthService(authRepo),
	)
	orderHandler := handler.NewOrderHandler(
		appLogger,
		services.NewOrderService(db.NewOrderRepository(conn)),
	)
	balanceHandler := handler.NewBalanceHandler(
		appLogger,
		services.NewBalanceService(db.NewBalanceRepository(conn)),
	)

	// Регистрация маршрутов приложения
	authHandler.RegisterRoutes(publicAPI)
	orderHandler.RegisterRoutes(protectedAPI)
	balanceHandler.RegisterRoutes(protectedAPI)

	if err := endless.ListenAndServe(cfg.ServerAddress, r); err != nil {
		appLogger.Error(err.Error())
	}
	appLogger.Info(fmt.Sprintf("Server on %s stopped", cfg.ServerAddress))
}
