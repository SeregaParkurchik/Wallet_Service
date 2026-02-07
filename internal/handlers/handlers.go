package handlers

import (
	"log"
	"net/http"
	"wallet-service/internal/models"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	service *service.WalletService
}

func NewWalletHandler(s *service.WalletService) *WalletHandler {
	return &WalletHandler{service: s}
}

func (h *WalletHandler) HandleWalletOperation(c *gin.Context) {
	var req models.WalletRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	err := h.service.ProcessOperation(c.Request.Context(), req)
	if err != nil {

		log.Printf("Operation failed: %v", err)

		switch err.Error() {
		case "wallet not found":
			c.JSON(http.StatusNotFound, gin.H{"error": "wallet not found"})
			return
		case "insufficient funds":
			c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient funds"})
			return
		default:

			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (h *WalletHandler) GetBalance(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "walletId is required"})
		return
	}

	balance, err := h.service.GetBalance(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "wallet not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"walletId": id,
		"balance":  balance,
	})
}
