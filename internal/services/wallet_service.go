package services

import (
	"context"
	"time"
)

type WalletService struct {
	rpcURL string
}

func NewWalletService(rpc string) *WalletService {
	return &WalletService{rpcURL: rpc}
}

func (s *WalletService) FetchPortfolio(address string) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	return RunConcurrentFetch(ctx, s.rpcURL, address)
}
