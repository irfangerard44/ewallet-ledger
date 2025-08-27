package user

import (
	"context"
	"ewallet-ledger/pkg/db" // ganti sesuai module name kamu

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, u *User) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{
		db: pool,
	}
}

func (r *repository) Create(ctx context.Context, u *User) (*User, error) {
	query := `
		INSERT INTO users (full_name, email, password_hash, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at;
	`
	err := r.db.QueryRow(ctx, query, u.Name, u.Email, u.Password, u.CreatedAt).
		Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return nil, err
	}

	return u, nil
}

func (r *repository) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `SELECT id, full_name, email, password_hash, created_at FROM users WHERE email = $1 LIMIT 1`

	row := db.Pool.QueryRow(ctx, query, email)
	u := &User{}
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}
