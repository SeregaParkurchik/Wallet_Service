package service

import (
	"context"
	"wallet-service/internal/models"
	"wallet-service/internal/storage"
)

type WalletService struct {
	repo storage.WalletStorage
}

func NewWalletService(repo storage.WalletStorage) *WalletService {
	return &WalletService{
		repo: repo,
	}
}

func (s *WalletService) ProcessOperation(ctx context.Context, req models.WalletRequest) error {
	return s.repo.UpdateWalletBalance(ctx, req.WalletID, req.Amount, req.OperationType)
}

func (s *WalletService) GetBalance(ctx context.Context, id string) (int64, error) {
	return s.repo.GetBalance(ctx, id)
}
