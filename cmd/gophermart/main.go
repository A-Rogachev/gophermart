package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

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
	orderRepo := db.NewOrderRepository(conn)
	balanceRepo := db.NewBalanceRepository(conn)
	accrualRepo := db.NewAccrualRepository(conn)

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
	balanceHandler := handler.NewBalanceHandler(
		appLogger,
		services.NewBalanceService(balanceRepo),
	)
	orderHandler := handler.NewOrderHandler(
		appLogger,
		services.NewOrderService(orderRepo),
	)

	// Регистрация маршрутов приложения
	authHandler.RegisterRoutes(publicAPI)
	balanceHandler.RegisterRoutes(protectedAPI)
	orderHandler.RegisterRoutes(protectedAPI)

	// Клиент для обновления бонусного баланса пользователей
	accrualClient := services.NewAccrualClient(
		cfg.AccrualSysCfg.Address,
		accrualRepo,
		&http.Client{Timeout: time.Duration(20 * time.Second)},
		appLogger,
	)
	go accrualClient.CheckAccrual(context.Background())
	defer accrualClient.Close()

	if err := endless.ListenAndServe(cfg.ServerAddress, r); err != nil {
		appLogger.Error(err.Error())
	}
	appLogger.Info(fmt.Sprintf("Server on %s stopped", cfg.ServerAddress))
}
