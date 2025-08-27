package user

import (
	"context"
	"errors"
	"ewallet-ledger/internal/wallet"
	"fmt"

	pb "ewallet-ledger/ewallet-ledger/proto"
	"ewallet-ledger/pkg/auth"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserGRPCServer struct {
	pb.UnimplementedUserServiceServer
	Service       Service // alias untuk Service interface
	JWT           auth.JWTManagerInterface
	WalletService wallet.Service
}

type UserServiceInterface interface {
	Register(ctx context.Context, name, email, password string) (*User, error)
	Login(ctx context.Context, email, password string) (*User, error)
	CreateWallet(ctx context.Context, userID uuid.UUID) (*wallet.Wallet, error)
}

func (s *UserGRPCServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	user, err := s.Service.Register(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	_, err = s.WalletService.CreateWallet(ctx, user.ID)
	if err != nil {
		fmt.Println("error create wallet:", err)
		return nil, err
	}

	token, err := s.JWT.GenerateToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &pb.RegisterResponse{
		Id:    user.ID.String(),
		Name:  user.Name,
		Email: user.Email,
		Token: token,
	}, nil
}

func (s *UserGRPCServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	user, err := s.Service.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	token, err := s.JWT.GenerateToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{
		Id:    user.ID.String(),
		Name:  user.Name,
		Email: user.Email,
		Token: token,
	}, nil
}

func comparePassword(hashedPwd string, plainPwd string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPwd), []byte(plainPwd)); err != nil {
		return errors.New("password salah")
	}
	return nil
}
