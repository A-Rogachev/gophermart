package main

import (
	"log"

	http "github.com/A-Rogachev/gophermart/internal/adapters/http"
	"github.com/A-Rogachev/gophermart/internal/adapters/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err.Error())
	}

	r := gin.New()

	log := logger.GetLogger(cfg.LogLevel)
	r.Use(http.LogMiddleware(log))
	r.Use(gin.Recovery())

	api := r.Group("/api/")

	userHandler := http.NewUserHandler(log)
	orderHandler := http.NewOrderHandler(log)

	userHandler.RegisterRoutes(api)
	orderHandler.RegisterRoutes(api)

	r.Run(cfg.ServerAddress)
}
