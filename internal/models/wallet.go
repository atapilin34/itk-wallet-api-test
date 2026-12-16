package models

import "time"

type Wallet struct {
	UUID      string    `json:"uuid"`
	Amount    int64     `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

type OperationType string

const (
	OperationDeposit  OperationType = "DEPOSIT"
	OperationWithdraw OperationType = "WITHDRAW"
)

type WalletOperation struct {
	ID         int64         `json:"id"`
	WalletUUID string        `json:"wallet_uuid"`
	Type       OperationType `json:"operation_type"`
	Amount     int64         `json:"amount"`
	CreatedAt  time.Time     `json:"created_at"`
}
