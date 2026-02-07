package storage

import (
	"context"
	"wallet-service/internal/models"

	"github.com/gofrs/uuid"
)

type MockStorage struct {
	BalanceToReturn int64
	ErrToReturn     error
	LastWalletID    uuid.UUID
}

func (m *MockStorage) GetBalance(ctx context.Context, id string) (int64, error) {
	return m.BalanceToReturn, m.ErrToReturn
}

func (m *MockStorage) UpdateWalletBalance(ctx context.Context, id uuid.UUID, amount int64, op models.OperationType) error {
	m.LastWalletID = id
	return m.ErrToReturn
}
