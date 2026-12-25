package domain

import (
	"errors"
	"fmt"
)

var (
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrCurrencyMismatch    = errors.New("currency mismatch")
	ErrSameWallet          = errors.New("same wallet")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrNilEntity           = errors.New("nil entity")
)

type ValidationError struct {
	Field  string
	Reason string
}

type InsufficientBalanceError struct {
	WalletID  string
	Currency  string
	Available int64
	Required  int64
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on: %s: %s", e.Field, e.Reason)
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf("insufficient balance for wallet %s (%s): available %d, required %d", e.WalletID, e.Currency, e.Available, e.Required)
}

func (e *InsufficientBalanceError) Unwrap() error {
	return ErrInsufficientBalance
}
