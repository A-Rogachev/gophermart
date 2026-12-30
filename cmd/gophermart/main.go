package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/A-Rogachev/gophermart/internal/adapters/http/handler"
	"github.com/A-Rogachev/gophermart/internal/adapters/http/middleware"
	"github.com/go-playground/validator/v10"

	"github.com/A-Rogachev/gophermart/internal/adapters/logger"
	db "github.com/A-Rogachev/gophermart/internal/adapters/repository/postgres"
	"github.com/A-Rogachev/gophermart/internal/core/services"
	"github.com/fvbock/endless"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.LoggingMiddleware(appLogger))
	r.Use(middleware.GzipMiddleware(appLogger))

	rg := r.Group("/api/user")

	publicAPI, protectedAPI := rg.Group("/"), rg.Group("/")
	protectedAPI.Use(middleware.AuthMiddleware(authRepo))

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

	authHandler.RegisterRoutes(publicAPI)
	balanceHandler.RegisterRoutes(protectedAPI)
	orderHandler.RegisterRoutes(protectedAPI)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	accrualClient, err := services.NewAccrualClient(
		cfg.AccrualSysCfg.Address,
		accrualRepo,
		&http.Client{Timeout: time.Duration(10 * time.Second)},
		appLogger,
	)
	if err != nil {
		appLogger.Error(err.Error())
		return
	}
	go accrualClient.Run(ctx)
	defer accrualClient.Stop()

	if err := endless.ListenAndServe(cfg.ServerAddress, r); err != nil {
		appLogger.Error(err.Error())
	}
	appLogger.Info(fmt.Sprintf("Server on %s stopped", cfg.ServerAddress))
}
