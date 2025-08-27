package wallet

import (
	"context"
	"fmt"

	pb "ewallet-ledger/ewallet-ledger/proto"

	"github.com/google/uuid"
)

type WalletGRPCServer struct {
	pb.UnimplementedWalletServiceServer
	Service Service
}

func (s *WalletGRPCServer) TopUp(ctx context.Context, req *pb.TopUpRequest) (*pb.WalletResponse, error) {
	walletID, err := uuid.Parse(req.WalletId)
	if err != nil {
		return nil, fmt.Errorf("invalid wallet_id: %w", err)
	}

	w, err := s.Service.TopUp(ctx, walletID, req.Amount)
	if err != nil {
		return nil, err
	}

	return &pb.WalletResponse{
		Id:      w.ID.String(),
		Balance: w.Balance,
	}, nil
}

func (s *WalletGRPCServer) Withdraw(ctx context.Context, req *pb.WithdrawRequest) (*pb.WalletResponse, error) {
	walletID, err := uuid.Parse(req.WalletId)
	if err != nil {
		return nil, fmt.Errorf("invalid wallet_id: %w", err)
	}

	w, err := s.Service.Withdraw(ctx, walletID, req.Amount)
	if err != nil {
		return nil, err
	}

	return &pb.WalletResponse{
		Id:      w.ID.String(),
		Balance: w.Balance,
	}, nil
}

func (s *WalletGRPCServer) Transfer(ctx context.Context, req *pb.TransferRequest) (*pb.TransferResponse, error) {
	fromWalletID, err := uuid.Parse(req.FromWalletId)
	if err != nil {
		return nil, fmt.Errorf("invalid from_wallet_id: %w", err)
	}

	toWalletID, err := uuid.Parse(req.ToWalletId)
	if err != nil {
		return nil, fmt.Errorf("invalid to_wallet_id: %w", err)
	}

	wFrom, wTo, err := s.Service.Transfer(ctx, fromWalletID, toWalletID, req.Amount)
	if err != nil {
		return nil, err
	}

	return &pb.TransferResponse{
		FromWalletId:      wFrom.ID.String(),
		ToWalletId:        wTo.ID.String(),
		Amount:            req.Amount,
		FromWalletBalance: wFrom.Balance,
		ToWalletBalance:   wTo.Balance,
	}, nil
}
