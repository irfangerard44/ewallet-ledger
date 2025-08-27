package transaction

import (
	"context"
	"ewallet-ledger/pkg/db"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, tx *Transaction) error
	GetByWalletID(ctx context.Context, walletID uuid.UUID) ([]Transaction, error)
	UpdateStatus(ctx context.Context, txID uuid.UUID, status string) error
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, tx *Transaction) error {
	query := `
		INSERT INTO transactions (wallet_id, type, amount, status, reference_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	fmt.Println("asdawkjdalkj")
	err := r.db.QueryRow(ctx, query,
		tx.WalletID, tx.Type, tx.Amount, tx.Status, tx.ReferenceID,
	).Scan(&tx.ID, &tx.CreatedAt, &tx.UpdatedAt)
	fmt.Println("asdawkjdalkj")
	fmt.Println(err)
	return err
}

func (r *repository) GetByWalletID(ctx context.Context, walletID uuid.UUID) ([]Transaction, error) {
	query := `
		SELECT id, wallet_id, type, amount, status, reference_id, created_at, updated_at
		FROM transactions
		WHERE wallet_id=$1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query, walletID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(&tx.ID, &tx.WalletID, &tx.Type, &tx.Amount, &tx.Status, &tx.ReferenceID, &tx.CreatedAt, &tx.UpdatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	return transactions, nil
}
func (r *repository) UpdateStatus(ctx context.Context, txID uuid.UUID, status string) error {
	query := `UPDATE transactions SET status=$1, updated_at=NOW() WHERE id=$2`
	_, err := db.Pool.Exec(ctx, query, status, txID)
	return err
}
