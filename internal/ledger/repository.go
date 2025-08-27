package ledger

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateTx(ctx context.Context, tx pgx.Tx, entry *LedgerEntry) error
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) CreateTx(ctx context.Context, tx pgx.Tx, entry *LedgerEntry) error {
	query := `INSERT INTO ledger_entries (transaction_id, wallet_id, entry_type, amount, created_at) 
              VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(ctx, query, entry.TransactionID, entry.WalletID, entry.EntryType, entry.Amount, time.Now())
	return err
}
