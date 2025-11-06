package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"hw3/domain"
)

type FileRepository struct {
	dataDir string
	mu      sync.RWMutex
}

// New
func NewFileRepository(dataDir string) (*FileRepository, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	return &FileRepository{
		dataDir: dataDir,
	}, nil
}

// Get Balance
func (r *FileRepository) GetBalance(ctx context.Context, userID int) (*domain.Balance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	balance, err := r.readBalance(userID)
	if err != nil {
		if os.IsNotExist(err) {
			return &domain.Balance{
				UserID: userID,
				Amount: 0,
			}, nil
		}
		return nil, fmt.Errorf("failed to read balance: %w", err)
	}

	return balance, nil
}

// Update Balance
func (r *FileRepository) UpdateBalance(ctx context.Context, balance *domain.Balance) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if balance.Amount < 0 {
		return domain.ErrInsufficientFunds
	}

	return r.writeBalance(balance)
}

// Transfer
func (r *FileRepository) Transfer(ctx context.Context, fromUserID, toUserID, amount int) error {
	if fromUserID == toUserID {
		return domain.ErrSameUser
	}

	if amount <= 0 {
		return domain.ErrNegativeAmount
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	fromBalance, err := r.readBalance(fromUserID)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.ErrInsufficientFunds
		}
		return fmt.Errorf("failed to read sender balance: %w", err)
	}

	// Check if sender has enough money
	if fromBalance.Amount < amount {
		return domain.ErrInsufficientFunds
	}

	toBalance, err := r.readBalance(toUserID)
	if err != nil {
		if os.IsNotExist(err) {
			toBalance = &domain.Balance{
				UserID: toUserID,
				Amount: 0,
			}
		} else {
			return fmt.Errorf("failed to read receiver balance: %w", err)
		}
	}

	// Update balnce
	fromBalance.Amount -= amount
	toBalance.Amount += amount

	if err := r.writeBalance(fromBalance); err != nil {
		return fmt.Errorf("failed to write sender balance: %w", err)
	}

	if err := r.writeBalance(toBalance); err != nil {
		// back to sender balance
		fromBalance.Amount += amount
		r.writeBalance(fromBalance)
		return fmt.Errorf("failed to write receiver balance: %w", err)
	}

	return nil
}


func (r *FileRepository) readBalance(userID int) (*domain.Balance, error) {
	filePath := r.getUserFilePath(userID)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var balance domain.Balance
	if err := json.Unmarshal(data, &balance); err != nil {
		return nil, fmt.Errorf("failed to unmarshal balance: %w", err)
	}

	return &balance, nil
}

func (r *FileRepository) writeBalance(balance *domain.Balance) error {
	filePath := r.getUserFilePath(balance.UserID)

	data, err := json.Marshal(balance)
	if err != nil {
		return fmt.Errorf("failed to marshal balance: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (r *FileRepository) getUserFilePath(userID int) string {
	return filepath.Join(r.dataDir, fmt.Sprintf("user_%d.json", userID))
}
