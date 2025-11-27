package domain

import "context"

// Balance
type Balance struct {
	UserID int `json:"userId"`
	Amount int `json:"amount"`
}

type BalanceRepository interface {
	GetBalance(ctx context.Context, userID int) (*Balance, error)
	UpdateBalance(ctx context.Context, balance *Balance) error
	Transfer(ctx context.Context, fromUserID, toUserID, amount int) error
}
