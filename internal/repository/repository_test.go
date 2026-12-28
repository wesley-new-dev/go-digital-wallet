package repository

import (
	"errors"
	"strings"
	"testing"

	"wallet/internal/domain"
)

func TestInMemoryWalletRepositorySaveAndFindByID(t *testing.T) {
	repo := NewInMemoryWalletRepository()
	wallet, err := domain.NewWallet("wallet-1", "BRL", 100)
	if err != nil {
		t.Fatalf("NewWallet() error = %v", err)
	}

	if err := repo.Save(wallet); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := repo.FindByID(wallet.ID)
	if err != nil {
		t.Fatalf("FindByID(existing) error = %v", err)
	}
	if got.ID != wallet.ID || got.Currency != wallet.Currency || got.Balance != wallet.Balance {
		t.Fatalf("FindByID(existing) = %#v, want wallet %#v", got, wallet)
	}

	if _, err := repo.FindByID("missing"); !errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("FindByID(missing) error = %v, want ErrWalletNotFound", err)
	} else if !strings.Contains(err.Error(), "missing") {
		t.Fatalf("FindByID(missing) error = %v, want missing ID in message", err)
	}
}

func TestInMemoryWalletRepositoryRejectsNil(t *testing.T) {
	var nilRepo *InMemoryWalletRepository
	repo := NewInMemoryWalletRepository()
	wallet, err := domain.NewWallet("wallet-1", "BRL", 100)
	if err != nil {
		t.Fatalf("NewWallet() error = %v", err)
	}
	other, err := domain.NewWallet("wallet-2", "BRL", 50)
	if err != nil {
		t.Fatalf("NewWallet() error = %v", err)
	}

	t.Run("Save rejects nil repository", func(t *testing.T) {
		if err := nilRepo.Save(wallet); err == nil {
			t.Fatal("Save() error = nil, want nil-repository error")
		}
	})
	t.Run("Save rejects nil wallet", func(t *testing.T) {
		if err := repo.Save(nil); err == nil {
			t.Fatal("Save() error = nil, want nil-wallet error")
		}
	})
	t.Run("FindByID rejects nil repository", func(t *testing.T) {
		if _, err := nilRepo.FindByID("wallet-1"); err == nil {
			t.Fatal("FindByID() error = nil, want nil-repository error")
		}
	})
	t.Run("SaveTransfer rejects nil repository", func(t *testing.T) {
		if err := nilRepo.SaveTransfer(wallet, other); err == nil {
			t.Fatal("SaveTransfer() error = nil, want nil-repository error")
		}
	})
	t.Run("SaveTransfer rejects nil wallets", func(t *testing.T) {
		for _, pair := range [][2]*domain.Wallet{{nil, other}, {wallet, nil}} {
			if err := repo.SaveTransfer(pair[0], pair[1]); err == nil {
				t.Fatal("SaveTransfer() error = nil, want nil-wallet error")
			}
		}
	})
}

func TestInMemoryWalletRepositorySaveTransferUpdatesBothWallets(t *testing.T) {
	repo := NewInMemoryWalletRepository()
	from, err := domain.NewWallet("from", "BRL", 100)
	if err != nil {
		t.Fatalf("NewWallet(from) error = %v", err)
	}
	to, err := domain.NewWallet("to", "BRL", 25)
	if err != nil {
		t.Fatalf("NewWallet(to) error = %v", err)
	}
	if err := repo.Save(from); err != nil {
		t.Fatalf("Save(from) error = %v", err)
	}
	if err := repo.Save(to); err != nil {
		t.Fatalf("Save(to) error = %v", err)
	}

	from.Balance = 70
	to.Balance = 55
	if err := repo.SaveTransfer(from, to); err != nil {
		t.Fatalf("SaveTransfer() error = %v", err)
	}

	savedFrom, err := repo.FindByID(from.ID)
	if err != nil {
		t.Fatalf("FindByID(from) error = %v", err)
	}
	savedTo, err := repo.FindByID(to.ID)
	if err != nil {
		t.Fatalf("FindByID(to) error = %v", err)
	}
	if savedFrom.Balance != 70 || savedTo.Balance != 55 {
		t.Fatalf("saved balances = (%d, %d), want (70, 55)", savedFrom.Balance, savedTo.Balance)
	}
}
