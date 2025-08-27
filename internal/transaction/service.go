package transaction

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	RecordTransactionTx(ctx context.Context, tx pgx.Tx, walletID uuid.UUID, txType string, amount int64, referenceID string) (*Transaction, error)
	CreateTransaction(ctx context.Context, walletID uuid.UUID, tType string, amount int64, refID string) (*Transaction, error)
	GetTransactions(ctx context.Context, walletID uuid.UUID) ([]Transaction, error)
	UpdateStatus(ctx context.Context, txID uuid.UUID, status string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateTransaction(ctx context.Context, walletID uuid.UUID, tType string, amount int64, refID string) (*Transaction, error) {
	tx := &Transaction{
		WalletID:    walletID,
		Type:        tType,
		Amount:      amount,
		Status:      "PENDING",
		ReferenceID: refID,
	}

	err := s.repo.Create(ctx, tx)
	if err != nil {
		return nil, err
	}

	return tx, nil
}

func (s *service) GetTransactions(ctx context.Context, walletID uuid.UUID) ([]Transaction, error) {
	return s.repo.GetByWalletID(ctx, walletID)
}
func (s *service) RecordTransactionTx(ctx context.Context, tx pgx.Tx, walletID uuid.UUID, txType string, amount int64, referenceID string) (*Transaction, error) {
	t := &Transaction{
		ID:          uuid.New(),
		WalletID:    walletID,
		Type:        txType,
		Amount:      amount,
		Status:      "PENDING",
		ReferenceID: referenceID,
	}

	// Masukkan transaksi ke DB menggunakan tx
	query := `
		INSERT INTO transactions (id, wallet_id, type, amount, status, reference_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`
	err := tx.QueryRow(ctx, query, t.ID, t.WalletID, t.Type, t.Amount, t.Status, t.ReferenceID).
		Scan(&t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return t, nil
}
func (s *service) UpdateStatus(ctx context.Context, txID uuid.UUID, status string) error {
	return s.repo.UpdateStatus(ctx, txID, status)
}
