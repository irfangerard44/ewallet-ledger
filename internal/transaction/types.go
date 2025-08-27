package transaction

import (
	"time"

	"github.com/google/uuid"
)

type CreateTransactionRequest struct {
	Type        string `json:"type"` // TOPUP, TRANSFER, WITHDRAW
	Amount      int64  `json:"amount"`
	ReferenceID string `json:"reference_id,omitempty"`
}

type TransactionResponse struct {
	ID          uuid.UUID `json:"id"`
	WalletID    uuid.UUID `json:"wallet_id"`
	Type        string    `json:"type"`
	Amount      int64     `json:"amount"`
	Status      string    `json:"status"`
	ReferenceID string    `json:"reference_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
