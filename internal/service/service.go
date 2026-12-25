package service

import (
	"errors"
	"fmt"
	"wallet/internal/domain"
)

type IdempotencyStore interface {
	Get(key string) (string, bool)
	RegisterIfNew(key, txID string) (bool, string, error)
}

type WalletRepository interface {
	FindByID(id string) (*domain.Wallet, error)
	SaveTransfer(from, to *domain.Wallet) error
}

type TransferService struct {
	Store   IdempotencyStore
	Wallets WalletRepository
}

func NewTransferService(wallets WalletRepository, store IdempotencyStore) (*TransferService, error) {
	if store == nil {
		return nil, errors.New("store cannot be nil")
	}
	if wallets == nil {
		return nil, errors.New("wallets cannot be nil")
	}

	return &TransferService{Store: store, Wallets: wallets}, nil
}

type TransferInput struct {
	FromWalletID   string
	ToWalletID     string
	Amount         int64
	Currency       string
	IdempotencyKey string
}

type TransferOutput struct {
	TransactionID string
	Replayed      bool
}

func (s *TransferService) ExecuteTransfer(input TransferInput) (TransferOutput, error) {
	if s == nil {
		return TransferOutput{}, errors.New("transfer service cannot be nil")
	}
	if s.Store == nil {
		return TransferOutput{}, errors.New("store cannot be nil")
	}
	if s.Wallets == nil {
		return TransferOutput{}, errors.New("wallets cannot be nil")
	}
	if input.FromWalletID == "" {
		return TransferOutput{}, &domain.ValidationError{Field: "from_wallet_id", Reason: "cannot be empty"}
	}
	if input.ToWalletID == "" {
		return TransferOutput{}, &domain.ValidationError{Field: "to_wallet_id", Reason: "cannot be empty"}
	}
	if input.IdempotencyKey == "" {
		return TransferOutput{}, &domain.ValidationError{Field: "idempotency_key", Reason: "cannot be empty"}
	}
	if input.FromWalletID == input.ToWalletID {
		return TransferOutput{}, &domain.ValidationError{Field: "to_wallet_id", Reason: "cannot be the same as from_wallet_id"}
	}

	money, err := domain.NewMoney(input.Amount, input.Currency)
	if err != nil {
		return TransferOutput{}, fmt.Errorf("validate transfer amount: %w", err)
	}

	if existingTxID, ok := s.Store.Get(input.IdempotencyKey); ok {
		return TransferOutput{
			TransactionID: existingTxID,
			Replayed:      true,
		}, nil
	}

	walletFrom, err := s.Wallets.FindByID(input.FromWalletID)
	if err != nil {
		return TransferOutput{}, fmt.Errorf("load source wallet %s: %w", input.FromWalletID, err)
	}

	walletTo, err := s.Wallets.FindByID(input.ToWalletID)
	if err != nil {
		return TransferOutput{}, fmt.Errorf("load destination wallet %s: %w", input.ToWalletID, err)
	}

	if walletFrom == nil {
		return TransferOutput{}, fmt.Errorf("load source wallet %s: %w", input.FromWalletID, domain.ErrWalletNotFound)
	}
	if walletTo == nil {
		return TransferOutput{}, fmt.Errorf("load destination wallet %s: %w", input.ToWalletID, domain.ErrWalletNotFound)
	}

	err = domain.Transfer(walletFrom, walletTo, money)
	if err != nil {
		return TransferOutput{}, fmt.Errorf("execute transfer: %w", err)
	}

	err = s.Wallets.SaveTransfer(walletFrom, walletTo)
	if err != nil {
		return TransferOutput{}, fmt.Errorf("save transfer: %w", err)
	}

	txID := input.IdempotencyKey
	if recent := walletFrom.RecentTransactions(1); len(recent) > 0 && recent[0].ID != "" {
		txID = recent[0].ID
	}

	alreadyExists, storedTxID, err := s.Store.RegisterIfNew(input.IdempotencyKey, txID)
	if err != nil {
		return TransferOutput{}, fmt.Errorf("register idempotency: %w", err)
	}

	if alreadyExists {
		if storedTxID == "" {
			storedTxID = txID
		}
		return TransferOutput{
			TransactionID: storedTxID,
			Replayed:      true,
		}, nil
	}

	return TransferOutput{TransactionID: txID, Replayed: false}, nil
}
