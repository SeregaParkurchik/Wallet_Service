package service

import (
	"context"
	"testing"
	"wallet-service/internal/storage"
)

func TestGetBalance_Service(t *testing.T) {
	mockRepo := &storage.MockStorage{
		BalanceToReturn: 777,
		ErrToReturn:     nil,
	}

	svc := NewWalletService(mockRepo)

	balance, err := svc.GetBalance(context.Background(), "some-id")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if balance != 777 {
		t.Errorf("Expected balance 777, got %d", balance)
	}
}
