package wallet

import "github.com/google/uuid"

// Request untuk top-up saldo
type TopUpRequest struct {
	Amount int64 `json:"amount"`
}

type TransferRequest struct {
	ToWalletID string `json:"to_wallet_id" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
}

type WalletResponse struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Balance  int64     `json:"balance"`
	Currency string    `json:"currency"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
type WithdrawRequest struct {
	Amount int64 `json:"amount" binding:"required"`
}
