package routes

import (
	"wallet-service/internal/handlers"

	"github.com/gin-gonic/gin"
)

func InitRoutes(h *handlers.WalletHandler) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.POST("/wallet", h.HandleWalletOperation)
		v1.GET("/wallets/:id", h.GetBalance)
	}

	return r
}
