package main

import (
	http "github.com/A-Rogachev/gophermart/internal/adapters/http"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	api := r.Group("/api/")
	http.RegisterUserRoutes(api)
	http.RegisterOrderRoutes(api)

	r.Run(":8080")
}
