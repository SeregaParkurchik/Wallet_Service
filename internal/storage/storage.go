package storage

import (
	"context"
	"fmt"

	"wallet-service/internal/models"

	"github.com/gofrs/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WalletStorage interface {
	UpdateWalletBalance(ctx context.Context, walletID uuid.UUID, amount int64, op models.OperationType) error
	GetBalance(ctx context.Context, id string) (int64, error)
}

type PostgresStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresStorage(pool *pgxpool.Pool) *PostgresStorage {
	return &PostgresStorage{pool: pool}
}

func (s *PostgresStorage) UpdateWalletBalance(ctx context.Context, walletID uuid.UUID, amount int64, op models.OperationType) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var currentBalance int64

	err = tx.QueryRow(ctx, "SELECT balance FROM wallets WHERE id = $1 FOR UPDATE", walletID).Scan(&currentBalance)
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("wallet not found")
		}
		return fmt.Errorf("failed to get balance: %w", err)
	}

	var newBalance int64
	switch op {
	case models.Deposit:
		newBalance = currentBalance + amount
	case models.Withdraw:
		if currentBalance < amount {
			return fmt.Errorf("insufficient funds")
		}
		newBalance = currentBalance - amount
	default:
		return fmt.Errorf("unknown operation type")
	}

	_, err = tx.Exec(ctx, "UPDATE wallets SET balance = $1 WHERE id = $2", newBalance, walletID)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	return tx.Commit(ctx)
}

func (s *PostgresStorage) GetBalance(ctx context.Context, id string) (int64, error) {
	var balance int64
	query := "SELECT balance FROM wallets WHERE id = $1"
	err := s.pool.QueryRow(ctx, query, id).Scan(&balance)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, fmt.Errorf("wallet not found")
		}
		return 0, err
	}
	return balance, nil
}
