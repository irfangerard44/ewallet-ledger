package wallet

import (
	"context"
	"errors"
	"ewallet-ledger/internal/ledger"
	"ewallet-ledger/internal/transaction"
	"ewallet-ledger/pkg/db"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	TopUp(ctx context.Context, userID uuid.UUID, amount int64) (*Wallet, error)
	GetBalance(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	CreateWallet(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error)
	Transfer(ctx context.Context, fromWalletID, toWalletID uuid.UUID, amount int64) (*Wallet, *Wallet, error)
	Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) (*Wallet, error)
}

func NewService(repo Repository, txService transaction.Service, lService ledger.Service) *service {
	return &service{
		repo:               repo,      // ✅ pakai variabel
		transactionService: txService, // ✅ pakai variabel
		ledgerService:      lService,  // ✅ pakai variabel
	}
}

type service struct {
	repo               Repository
	transactionService transaction.Service
	ledgerService      ledger.Service
}

func (s *service) TopUp(ctx context.Context, walletID uuid.UUID, amount int64) (*Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	w, err := s.repo.GetByIDTx(ctx, tx, walletID)
	if err != nil {
		return nil, err
	}

	tr, err := s.transactionService.RecordTransactionTx(ctx, tx, walletID, "TOPUP", amount, uuid.NewString())
	if err != nil {
		return nil, err
	}

	w.Balance += amount
	w.UpdatedAt = time.Now()
	if err := s.repo.UpdateTx(ctx, tx, w); err != nil {
		s.transactionService.UpdateStatus(ctx, tr.ID, "FAILED")
		return nil, err
	}

	externalWalletID := uuid.Nil
	if err := s.ledgerService.RecordDoubleEntry(ctx, tx, tr.ID, externalWalletID, w.ID, amount); err != nil {
		s.transactionService.UpdateStatus(ctx, tr.ID, "FAILED")
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	if err := s.transactionService.UpdateStatus(ctx, tr.ID, "SUCCESS"); err != nil {
		return nil, err
	}

	return w, nil
}

func (s *service) Transfer(ctx context.Context, fromWalletID, toWalletID uuid.UUID, amount int64) (*Wallet, *Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	wFrom, err := s.repo.GetByIDTx(ctx, tx, fromWalletID)
	if err != nil {
		return nil, nil, err
	}
	fmt.Println(toWalletID)
	wTo, err := s.repo.GetByIDTx(ctx, tx, toWalletID)
	fmt.Println(wTo)
	if err != nil {
		return nil, nil, err
	}

	if wFrom.Balance < amount {
		return nil, nil, errors.New("saldo tidak cukup")
	}
	referenceID := uuid.NewString()
	trOut, err := s.transactionService.RecordTransactionTx(ctx, tx, fromWalletID, "TRANSFER_OUT", amount, referenceID)
	if err != nil {
		return nil, nil, err
	}

	trIn, err := s.transactionService.RecordTransactionTx(ctx, tx, toWalletID, "TRANSFER_IN", amount, referenceID)
	if err != nil {
		s.transactionService.UpdateStatus(ctx, trOut.ID, "FAILED")
		return nil, nil, err
	}

	wFrom.Balance -= amount
	wTo.Balance += amount
	now := time.Now()
	wFrom.UpdatedAt = now
	wTo.UpdatedAt = now

	if err := s.repo.UpdateTx(ctx, tx, wFrom); err != nil {
		s.transactionService.UpdateStatus(ctx, trOut.ID, "FAILED")
		s.transactionService.UpdateStatus(ctx, trIn.ID, "FAILED")
		return nil, nil, err
	}
	if err := s.repo.UpdateTx(ctx, tx, wTo); err != nil {
		s.transactionService.UpdateStatus(ctx, trOut.ID, "FAILED")
		s.transactionService.UpdateStatus(ctx, trIn.ID, "FAILED")
		return nil, nil, err
	}

	s.transactionService.UpdateStatus(ctx, trOut.ID, "SUCCESS")
	s.transactionService.UpdateStatus(ctx, trIn.ID, "SUCCESS")

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return wFrom, wTo, nil
}

func (s *service) GetBalance(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	return s.repo.GetByUserID(ctx, userID)
}
func (s *service) CreateWallet(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	w := &Wallet{
		UserID:   userID,
		Balance:  0,
		Currency: "IDR",
	}

	_, err := s.repo.Create(ctx, userID)
	if err != nil {
		return nil, err
	}

	return w, nil
}
func (s *service) GetByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *service) Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) (*Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	w, err := s.repo.GetByIDTx(ctx, tx, walletID)
	if err != nil {
		return nil, err
	}

	tr, err := s.transactionService.RecordTransactionTx(ctx, tx, walletID, "WITHDRAW", amount, uuid.NewString())
	if err != nil {
		return nil, err
	}

	if w.Balance < amount {
		s.transactionService.UpdateStatus(ctx, tr.ID, "FAILED")
		return nil, errors.New("saldo tidak cukup")
	}

	w.Balance -= amount
	w.UpdatedAt = time.Now()
	if err := s.repo.UpdateTx(ctx, tx, w); err != nil {
		s.transactionService.UpdateStatus(ctx, tr.ID, "FAILED")
		return nil, err
	}

	externalWalletID := uuid.Nil // ganti dengan wallet sumber tujuan
	if err := s.ledgerService.RecordDoubleEntry(ctx, tx, tr.ID, w.ID, externalWalletID, amount); err != nil {
		s.transactionService.UpdateStatus(ctx, tr.ID, "FAILED")
		return nil, err
	}

	s.transactionService.UpdateStatus(ctx, tr.ID, "SUCCESS")

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return w, nil
}
