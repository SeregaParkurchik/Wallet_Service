package models

import (
	"github.com/gofrs/uuid"
)

type OperationType string

const (
	Deposit  OperationType = "DEPOSIT"
	Withdraw OperationType = "WITHDRAW"
)

// Wallet представляет сущность кошелька в базе данных
type Wallet struct {
	ID      uuid.UUID `json:"walletId" db:"id"`
	Balance int64     `json:"balance" db:"balance"`
}

// WalletRequest описывает входящий JSON запрос
type WalletRequest struct {
	WalletID      uuid.UUID     `json:"walletId" binding:"required"`
	OperationType OperationType `json:"operationType" binding:"required,oneof=DEPOSIT WITHDRAW"`
	Amount        int64         `json:"amount" binding:"required,gt=0"`
}
