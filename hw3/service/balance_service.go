package service

import (
	"context"
	"hw3/domain"
)

// Balance
type BalanceService struct {
	repo domain.BalanceRepository
}

// New
func NewBalanceService(repo domain.BalanceRepository) *BalanceService {
	return &BalanceService{
		repo: repo,
	}
}

// Deposit
func (s *BalanceService) Deposit(ctx context.Context, userID, amount int) (*domain.Balance, error) {
	if amount <= 0 {
		return nil, domain.ErrNegativeAmount
	}

	// Get Balance
	balance, err := s.repo.GetBalance(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Add Money
	balance.Amount += amount

	// Update Balance
	if err := s.repo.UpdateBalance(ctx, balance); err != nil {
		return nil, err
	}

	return balance, nil
}

// Get Balance
func (s *BalanceService) GetBalance(ctx context.Context, userID int) (*domain.Balance, error) {
	return s.repo.GetBalance(ctx, userID)
}

// Transfer
func (s *BalanceService) Transfer(ctx context.Context, fromUserID, toUserID, amount int) error {
	if amount <= 0 {
		return domain.ErrNegativeAmount
	}

	if fromUserID == toUserID {
		return domain.ErrSameUser
	}

	return s.repo.Transfer(ctx, fromUserID, toUserID, amount)
}
