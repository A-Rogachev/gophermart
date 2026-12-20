package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	authRepo := db.NewAuthRepository(conn, appLogger)
	orderRepo := db.NewOrderRepository(conn, appLogger)
	balanceRepo := db.NewBalanceRepository(conn, appLogger)
	accrualRepo := db.NewAccrualRepository(conn, appLogger)

	r := gin.New()
	gin.SetMode(gin.ReleaseMode)
	r.Use(gin.Recovery())
	r.Use(mw.LoggingMiddleware(appLogger))
	r.Use(mw.GzipMiddleware(appLogger))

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

	// Клиент для обновления бонусного баланса пользователей - - - //
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	accrualClient := services.NewAccrualClient(
		cfg.AccrualSysCfg.Address,
		accrualRepo,
		&http.Client{Timeout: time.Duration(10 * time.Second)},
		appLogger,
	)
	go accrualClient.Run(ctx)
	defer accrualClient.Stop()
	// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - //

	if err := endless.ListenAndServe(cfg.ServerAddress, r); err != nil {
		appLogger.Error(err.Error())
	}
	appLogger.Info(fmt.Sprintf("Server on %s stopped", cfg.ServerAddress))
}
