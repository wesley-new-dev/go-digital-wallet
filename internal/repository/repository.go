package repository

import (
	"errors"
	"fmt"
	"sync"
	"wallet/internal/domain"
)

type InMemoryWalletRepository struct {
	mu      sync.RWMutex
	wallets map[string]*domain.Wallet
}

func NewInMemoryWalletRepository() *InMemoryWalletRepository {
	return &InMemoryWalletRepository{
		wallets: make(map[string]*domain.Wallet),
	}
}

func (r *InMemoryWalletRepository) Save(wallet *domain.Wallet) error {
	if r == nil {
		return errors.New("repository cannot be nil")
	}
	if wallet == nil {
		return errors.New("wallet cannot be nil")
	}

	cloned := wallet.Clone()
	if cloned == nil {
		return errors.New("wallet cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.wallets == nil {
		r.wallets = make(map[string]*domain.Wallet)
	}

	r.wallets[wallet.ID] = cloned
	return nil
}

func (r *InMemoryWalletRepository) FindByID(id string) (*domain.Wallet, error) {
	if r == nil {
		return nil, errors.New("repository cannot be nil")
	}
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.wallets == nil {
		return nil, fmt.Errorf("find wallet %s: %w", id, domain.ErrWalletNotFound)
	}

	wallet, ok := r.wallets[id]
	if !ok || wallet == nil {
		return nil, fmt.Errorf("find wallet %s: %w", id, domain.ErrWalletNotFound)
	}

	return wallet.Clone(), nil
}

func (r *InMemoryWalletRepository) SaveTransfer(from, to *domain.Wallet) error {
	if r == nil {
		return errors.New("repository cannot be nil")
	}
	if from == nil || to == nil {
		return errors.New("from or to cannot be nil")
	}
	if from.ID == "" || to.ID == "" {
		return errors.New("wallet ID cannot be empty")
	}
	if from.ID == to.ID {
		return errors.New("from and to wallets must be different")
	}

	clonedFrom := from.Clone()
	clonedTo := to.Clone()

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.wallets == nil {
		r.wallets = make(map[string]*domain.Wallet)
	}

	r.wallets[from.ID] = clonedFrom
	r.wallets[to.ID] = clonedTo

	return nil
}
