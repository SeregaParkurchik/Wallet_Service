package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"wallet-service/internal/service"
	"wallet-service/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestGetBalance_Handler(t *testing.T) {

	mockRepo := &storage.MockStorage{BalanceToReturn: 1234}
	svc := service.NewWalletService(mockRepo)
	h := NewWalletHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.GET("/api/v1/wallets/:id", h.GetBalance)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/wallets/550e8400-e29b-41d4-a716-446655440000", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
