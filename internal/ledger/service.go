package ledger

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	RecordDoubleEntry(ctx context.Context, tx pgx.Tx, transactionID, debitWalletID, creditWalletID uuid.UUID, amount int64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) RecordDoubleEntry(ctx context.Context, tx pgx.Tx, transactionID, debitWalletID, creditWalletID uuid.UUID, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}

	debitEntry := &LedgerEntry{
		TransactionID: transactionID,
		WalletID:      debitWalletID,
		EntryType:     "DEBIT",
		Amount:        amount,
		CreatedAt:     time.Now(),
	}

	creditEntry := &LedgerEntry{
		TransactionID: transactionID,
		WalletID:      creditWalletID,
		EntryType:     "CREDIT",
		Amount:        amount,
		CreatedAt:     time.Now(),
	}

	if debitWalletID != uuid.Nil {
		if err := s.repo.CreateTx(ctx, tx, debitEntry); err != nil {
			return err
		}
	}
	if creditWalletID != uuid.Nil {
		if err := s.repo.CreateTx(ctx, tx, creditEntry); err != nil {
			return err
		}
	}

	return nil
}
