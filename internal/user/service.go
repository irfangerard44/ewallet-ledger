package user

import (
	"context"
	"errors"
	"ewallet-ledger/internal/wallet"
	"ewallet-ledger/pkg/auth" // import JWT utils
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, name, email, password string) (*User, error)
	Login(ctx context.Context, email, password string) (*User, error)
}

func NewService(repo Repository, walletService wallet.Service) Service {
	return &service{repo: repo, walletService: walletService}
}

type service struct {
	repo          Repository
	jwt           auth.JWTManager
	walletService wallet.Service
}

func (s *service) Register(ctx context.Context, name, email, password string) (*User, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &User{
		Name:     name,
		Email:    email,
		Password: string(hashed),
	}
	user, err = s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	fmt.Println(user.ID)
	_, err = s.walletService.CreateWallet(ctx, user.ID)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return user, nil
}

func (s *service) Login(ctx context.Context, email, password string) (*User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("password salah")
	}

	return user, nil
}
