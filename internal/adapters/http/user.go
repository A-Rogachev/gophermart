package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/user")
	{
		users.POST("/register", register)
		users.POST("/login", login)
		users.POST("/orders", loadOrderNumber)
		users.GET("/orders", getLoadedOrders)
		users.GET("/balance", getBalance)
		users.POST("/balance/withdraw", debitFunds)
		users.GET("/withdrawals", withdrawalsInfo)

	}
}

func register(c *gin.Context)        { c.JSON(http.StatusOK, gin.H{"action": "register_user"}) }
func login(c *gin.Context)           { c.JSON(http.StatusCreated, gin.H{"action": "login_user"}) }
func loadOrderNumber(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"action": "load_order_number"}) }
func getLoadedOrders(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"action": "get_loaded_orders"}) }
func getBalance(c *gin.Context)      { c.JSON(http.StatusOK, gin.H{"action": "get_balance"}) }
func debitFunds(c *gin.Context)      { c.JSON(http.StatusOK, gin.H{"action": "debit_funds"}) }
func withdrawalsInfo(c *gin.Context) { c.JSON(http.StatusAccepted, gin.H{"action": "withdr_info"}) }
