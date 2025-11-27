package domain

import "errors"

var (
	// User don't have money
	ErrInsufficientFunds = errors.New("insufficient funds. You can't transfer money you don't have :)")

	// Amount is negative
	ErrNegativeAmount = errors.New("amount must be positive. You can't just take money from thin air :)")

	// Transfer to the same user
	ErrSameUser = errors.New("You can't transfer money to yourself :)")

	// User is not found
	ErrUserNotFound = errors.New("user not found, check one more time and be careful next time :)")
)
