package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterOrderRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/orders")
	{
		users.GET("/:number", getOrderInfo)
	}
}

func getOrderInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": fmt.Sprint(c.Param("number"))})
}
