package domain

import (
	"strings"
	"testing"
)

func TestNewMoney(t *testing.T) {
	t.Run("normalizes a valid currency", func(t *testing.T) {
		money, err := NewMoney(125, " brl ")
		if err != nil {
			t.Fatalf("NewMoney() error = %v", err)
		}
		if money.Amount != 125 || money.Currency != "BRL" {
			t.Fatalf("NewMoney() = %+v", money)
		}
	})

	tests := []struct {
		name     string
		amount   int64
		currency string
	}{
		{name: "currency too short", amount: 10, currency: "BR"},
		{name: "currency too long", amount: 10, currency: "BRLS"},
		{name: "negative amount", amount: -1, currency: "BRL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewMoney(tt.amount, tt.currency); err == nil {
				t.Fatal("NewMoney() error = nil")
			}
		})
	}
}

func TestNewWallet(t *testing.T) {
	wallet, err := NewWallet("wallet-1", " usd ", 100)
	if err != nil {
		t.Fatalf("NewWallet() error = %v", err)
	}
	if wallet.ID != "wallet-1" || wallet.Currency != "USD" || wallet.Balance != 100 {
		t.Fatalf("NewWallet() = %+v", wallet)
	}
	if wallet.CreatedAt.IsZero() || wallet.UpdatedAt != wallet.CreatedAt {
		t.Fatalf("wallet timestamps = created %v, updated %v", wallet.CreatedAt, wallet.UpdatedAt)
	}

	wallet, err = NewWallet("wallet-1", " usd ", 0)
	if err != nil {
		t.Fatalf("NewWallet() error = %v", err)
	}
	if wallet.ID != "wallet-1" || wallet.Currency != "USD" || wallet.Balance != 0 {
		t.Fatalf("NewWallet() = %+v", wallet)
	}
	if wallet.CreatedAt.IsZero() || wallet.UpdatedAt != wallet.CreatedAt {
		t.Fatalf("wallet timestamps = created %v, updated %v", wallet.CreatedAt, wallet.UpdatedAt)
	}

	tests := []struct {
		name     string
		id       string
		currency string
		balance  int64
	}{
		{name: "empty id", currency: "BRL", balance: 10},
		{name: "invalid currency", id: "w-1", currency: "BR", balance: 10},
		{name: "negative balance", id: "w-1", currency: "BRL", balance: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewWallet(tt.id, tt.currency, tt.balance); err == nil {
				t.Fatal("NewWallet() error = nil")
			}
		})
	}
}

func TestNewUser(t *testing.T) {
	user, err := NewUser("user-1", "  someone  ", " someone@example.com ")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if user.ID != "user-1" || user.FullName != "someone" || user.Email != "someone@example.com" {
		t.Fatalf("NewUser() = %+v", user)
	}
	if user.CreatedAt.IsZero() || user.UpdatedAt != user.CreatedAt {
		t.Fatalf("user timestamps = created %v, updated %v", user.CreatedAt, user.UpdatedAt)
	}

	tests := []struct {
		name     string
		id       string
		fullName string
		email    string
	}{
		{name: "empty id", fullName: "someone", email: "someone@example.com"},
		{name: "empty email", id: "u-1", fullName: "someone"},
		{name: "invalid email", id: "u-1", fullName: "someone", email: "someone@localhost"},
		{name: "name too short", id: "u-1", fullName: "A", email: "someone@example.com"},
		{name: "name too long", id: "u-1", fullName: strings.Repeat("A", 121), email: "someone@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewUser(tt.id, tt.fullName, tt.email); err == nil {
				t.Fatal("NewUser() error = nil")
			}
		})
	}
}

func TestWalletCredit(t *testing.T) {
	wallet := &Wallet{Currency: "BRL", Balance: 100}
	originalUpdatedAt := wallet.UpdatedAt

	if err := wallet.Credit(Money{Amount: 25, Currency: "BRL"}); err != nil {
		t.Fatalf("Credit() error = %v", err)
	}
	if wallet.Balance != 125 {
		t.Fatalf("wallet balance = %d, want 125", wallet.Balance)
	}
	if !wallet.UpdatedAt.After(originalUpdatedAt) {
		t.Fatal("Credit() did not update UpdatedAt")
	}

	tests := []struct {
		name   string
		wallet *Wallet
		money  Money
	}{
		{name: "nil wallet", money: Money{Amount: 10, Currency: "BRL"}},
		{name: "zero amount", wallet: &Wallet{Currency: "BRL", Balance: 10}, money: Money{Currency: "BRL"}},
		{name: "negative amount", wallet: &Wallet{Currency: "BRL", Balance: 10}, money: Money{Amount: -1, Currency: "BRL"}},
		{name: "different currency", wallet: &Wallet{Currency: "BRL", Balance: 10}, money: Money{Amount: 10, Currency: "USD"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.wallet.Credit(tt.money); err == nil {
				t.Fatal("Credit() error = nil")
			}
		})
	}
}

func TestWalletDebit(t *testing.T) {
	t.Run("debits balance and updates timestamp", func(t *testing.T) {
		wallet := &Wallet{Currency: "BRL", Balance: 100}
		originalUpdatedAt := wallet.UpdatedAt

		if err := wallet.Debit(Money{Amount: 25, Currency: "BRL"}); err != nil {
			t.Fatalf("Debit() error = %v", err)
		}
		if wallet.Balance != 75 {
			t.Fatalf("wallet balance = %d, want 75", wallet.Balance)
		}
		if !wallet.UpdatedAt.After(originalUpdatedAt) {
			t.Fatal("Debit() did not update UpdatedAt")
		}
	})

	tests := []struct {
		name   string
		wallet *Wallet
		money  Money
	}{
		{name: "nil wallet", money: Money{Amount: 10, Currency: "BRL"}},
		{name: "zero amount", wallet: &Wallet{Currency: "BRL", Balance: 10}, money: Money{Currency: "BRL"}},
		{name: "negative amount", wallet: &Wallet{Currency: "BRL", Balance: 10}, money: Money{Amount: -1, Currency: "BRL"}},
		{name: "different currency", wallet: &Wallet{Currency: "BRL", Balance: 10}, money: Money{Amount: 1, Currency: "USD"}},
		{name: "insufficient balance", wallet: &Wallet{Currency: "BRL", Balance: 9}, money: Money{Amount: 10, Currency: "BRL"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeBalance := int64(0)
			if tt.wallet != nil {
				beforeBalance = tt.wallet.Balance
			}

			if err := tt.wallet.Debit(tt.money); err == nil {
				t.Fatal("Debit() error = nil")
			}
			if tt.wallet != nil && tt.wallet.Balance != beforeBalance {
				t.Fatalf("Debit() changed balance on error: got %d, want %d", tt.wallet.Balance, beforeBalance)
			}
		})
	}
}

func TestTransfer(t *testing.T) {
	from := &Wallet{ID: "from", Currency: "BRL", Balance: 100}
	to := &Wallet{ID: "to", Currency: "BRL", Balance: 20}

	if err := Transfer(from, to, Money{Amount: 30, Currency: "BRL"}); err != nil {
		t.Fatalf("Transfer() error = %v", err)
	}
	if from.Balance != 70 || to.Balance != 50 {
		t.Fatalf("balances = from %d, to %d", from.Balance, to.Balance)
	}
	if from.UpdatedAt.IsZero() || to.UpdatedAt.IsZero() {
		t.Fatal("Transfer() did not update wallet timestamps")
	}

	same := &Wallet{ID: "same", Currency: "BRL", Balance: 10}
	tests := []struct {
		name   string
		from   *Wallet
		to     *Wallet
		amount Money
	}{
		{name: "nil from", to: &Wallet{ID: "to", Currency: "BRL"}, amount: Money{Amount: 1, Currency: "BRL"}},
		{name: "nil to", from: &Wallet{ID: "from", Currency: "BRL", Balance: 10}, amount: Money{Amount: 1, Currency: "BRL"}},
		{name: "same wallet", from: &Wallet{ID: "same", Currency: "BRL", Balance: 10}, to: &Wallet{ID: "same", Currency: "BRL"}, amount: Money{Amount: 1, Currency: "BRL"}},
		{name: "same pointer", from: same, to: same, amount: Money{Amount: 1, Currency: "BRL"}},
		{name: "zero amount", from: &Wallet{ID: "from", Currency: "BRL", Balance: 10}, to: &Wallet{ID: "to", Currency: "BRL"}, amount: Money{Currency: "BRL"}},
		{name: "insufficient balance", from: &Wallet{ID: "from", Currency: "BRL", Balance: 9}, to: &Wallet{ID: "to", Currency: "BRL"}, amount: Money{Amount: 10, Currency: "BRL"}},
		{name: "source currency mismatch", from: &Wallet{ID: "from", Currency: "BRL", Balance: 10}, to: &Wallet{ID: "to", Currency: "USD"}, amount: Money{Amount: 1, Currency: "USD"}},
		{name: "destination currency mismatch", from: &Wallet{ID: "from", Currency: "BRL", Balance: 10}, to: &Wallet{ID: "to", Currency: "USD"}, amount: Money{Amount: 1, Currency: "BRL"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeFromBalance, beforeToBalance := int64(0), int64(0)
			if tt.from != nil {
				beforeFromBalance = tt.from.Balance
			}
			if tt.to != nil {
				beforeToBalance = tt.to.Balance
			}

			if err := Transfer(tt.from, tt.to, tt.amount); err == nil {
				t.Fatal("Transfer() error = nil")
			}
			if tt.from != nil && tt.from.Balance != beforeFromBalance {
				t.Errorf("Transfer() changed from balance on error: got %d, want %d", tt.from.Balance, beforeFromBalance)
			}
			if tt.to != nil && tt.to.Balance != beforeToBalance {
				t.Errorf("Transfer() changed to balance on error: got %d, want %d", tt.to.Balance, beforeToBalance)
			}
		})
	}
}

func TestApplyUserUpdate(t *testing.T) {
	t.Run("updates both provided fields", func(t *testing.T) {
		user := &User{FullName: "someone", Email: "someone@example.com"}
		fullName := "someone updated"
		email := "someoneUpdated@example.com"

		if err := user.ApplyUpdate(UpdateUserInput{FullName: &fullName, Email: &email}); err != nil {
			t.Fatalf("ApplyUpdate() error = %v", err)
		}
		if user.FullName != fullName || user.Email != email {
			t.Fatalf("updated user = %+v", user)
		}
		if user.UpdatedAt.IsZero() {
			t.Fatal("ApplyUpdate() did not update UpdatedAt")
		}
	})

	t.Run("updates only full name", func(t *testing.T) {
		user := &User{FullName: "someone", Email: "someone@example.com"}
		fullName := "someone updated"

		if err := user.ApplyUpdate(UpdateUserInput{FullName: &fullName}); err != nil {
			t.Fatalf("ApplyUpdate() error = %v", err)
		}
		if user.FullName != fullName || user.Email != "someone@example.com" {
			t.Fatalf("unexpected user after name-only update: %+v", user)
		}
	})

	t.Run("updates only email", func(t *testing.T) {
		user := &User{FullName: "someone", Email: "someone@example.com"}
		email := "someoneUpdated@example.com"

		if err := user.ApplyUpdate(UpdateUserInput{Email: &email}); err != nil {
			t.Fatalf("ApplyUpdate() error = %v", err)
		}
		if user.FullName != "someone" || user.Email != email {
			t.Fatalf("unexpected user after email-only update: %+v", user)
		}
	})

	t.Run("rejects nil receiver", func(t *testing.T) {
		var user *User
		if err := user.ApplyUpdate(UpdateUserInput{}); err == nil {
			t.Fatal("ApplyUpdate() error = nil")
		}
	})

	tests := []struct {
		name  string
		input UpdateUserInput
	}{
		{name: "empty name", input: UpdateUserInput{FullName: new("")}},
		{name: "short name", input: UpdateUserInput{FullName: new("A")}},
		{name: "long name", input: UpdateUserInput{FullName: new(strings.Repeat("A", 121))}},
		{name: "empty email", input: UpdateUserInput{Email: new("")}},
		{name: "invalid email", input: UpdateUserInput{Email: new("not-an-email")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{FullName: "someone", Email: "someone@example.com"}
			beforeName, beforeEmail := user.FullName, user.Email
			if err := user.ApplyUpdate(tt.input); err == nil {
				t.Fatal("ApplyUpdate() error = nil")
			}
			if user.FullName != beforeName || user.Email != beforeEmail {
				t.Fatal("ApplyUpdate() mutated user after a validation error")
			}
		})
	}

	t.Run("valid name is not applied when email is invalid", func(t *testing.T) {
		user := &User{FullName: "someone", Email: "someone@example.com"}
		fullName, invalidEmail := "someone updated", "invalid-email"

		if err := user.ApplyUpdate(UpdateUserInput{FullName: &fullName, Email: &invalidEmail}); err == nil {
			t.Fatal("ApplyUpdate() error = nil")
		}
		if user.FullName != "someone" || user.Email != "someone@example.com" {
			t.Fatalf("ApplyUpdate() partially mutated user: %+v", user)
		}
	})

	t.Run("valid email is not applied when name is invalid", func(t *testing.T) {
		user := &User{FullName: "someone", Email: "someone@example.com"}
		invalidName, email := "A", "someoneUpdated@example.com"

		if err := user.ApplyUpdate(UpdateUserInput{FullName: &invalidName, Email: &email}); err == nil {
			t.Fatal("ApplyUpdate() error = nil")
		}
		if user.FullName != "someone" || user.Email != "someone@example.com" {
			t.Fatalf("ApplyUpdate() partially mutated user: %+v", user)
		}
	})
}
