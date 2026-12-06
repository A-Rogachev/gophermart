package main

import (
	http "github.com/A-Rogachev/gophermart/internal/adapters/http"
	"github.com/gin-gonic/gin"
)

func main() {
	// добавить адаптер для логгера
	// log := logger.GetLogger("info")
	// config, err := LoadConfig()
	// if err != nil {
	// 	log.Fatal(err)
	// }

	r := gin.Default()

	api := r.Group("/api/")

	userHandler, err := http.NewUserHandler()
	if err != nil {
		panic(err)
	}
	orderHandler, err := http.NewOrderHandler()
	if err != nil {
		panic(err)
	}

	userHandler.RegisterRoutes(api)
	orderHandler.RegisterRoutes(api)

	r.Run(":8080")
}
