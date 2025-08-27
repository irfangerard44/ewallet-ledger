package wallet

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	UpdateBalance(ctx context.Context, userID uuid.UUID, amount int64) error
	Create(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	GetByIDTx(ctx context.Context, tx pgx.Tx, walletID uuid.UUID) (*Wallet, error)
	UpdateTx(ctx context.Context, tx pgx.Tx, wallet *Wallet) error
}

type walletRepo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &walletRepo{db: db}
}

func (r *walletRepo) GetByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	w := &Wallet{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, balance, currency, created_at, updated_at FROM wallets WHERE user_id=$1`,
		userID).Scan(&w.ID, &w.UserID, &w.Balance, &w.Currency, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (r *walletRepo) Create(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	w := &Wallet{UserID: userID, Balance: 0, Currency: "IDR", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	err := r.db.QueryRow(ctx,
		`INSERT INTO wallets (user_id, balance, currency, created_at, updated_at) 
         VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		w.UserID, w.Balance, w.Currency, w.CreatedAt, w.UpdatedAt).Scan(&w.ID)
	if err != nil {
		return nil, err
	}
	return w, nil
}
func (r *walletRepo) GetByIDTx(ctx context.Context, tx pgx.Tx, walletID uuid.UUID) (*Wallet, error) {
	wallet := &Wallet{}
	query := `SELECT id, user_id, balance, currency, created_at, updated_at 
              FROM wallets WHERE id=$1 FOR UPDATE` // FOR UPDATE untuk row-level lock

	err := tx.QueryRow(ctx, query, walletID).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Balance,
		&wallet.Currency,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}
func (r *walletRepo) UpdateTx(ctx context.Context, tx pgx.Tx, wallet *Wallet) error {
	query := `UPDATE wallets SET balance=$1, updated_at=$2 WHERE id=$3`
	_, err := tx.Exec(ctx, query, wallet.Balance, wallet.UpdatedAt, wallet.ID)
	return err
}

func (r *walletRepo) UpdateBalance(ctx context.Context, userID uuid.UUID, amount int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE wallets SET balance = balance + $1, updated_at=$2 WHERE user_id=$3`,
		amount, time.Now(), userID)
	return err
}
