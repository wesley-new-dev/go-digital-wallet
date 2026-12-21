package domain

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type Money struct {
	Amount   int64
	Currency string
}

type Wallet struct {
	ID        string
	Currency  string
	Balance   int64
	CreatedAt time.Time
	UpdatedAt time.Time
	history   []Transaction
}

type User struct {
	ID        string
	FullName  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (w *Wallet) Clone() *Wallet {
	if w == nil {
		return nil
	}

	cloned := *w

	if len(w.history) > 0 {
		cloned.history = make([]Transaction, len(w.history))
		copy(cloned.history, w.history)
	} else {
		cloned.history = nil
	}

	return &cloned
}

func NewMoney(amount int64, currency string) (Money, error) {
	cleanCurrency := strings.TrimSpace(strings.ToUpper(currency))

	for i := 0; i < len(cleanCurrency); i++ {
		c := cleanCurrency[i]
		if c < 'A' || c > 'Z' {
			return Money{}, errors.New("currency must have exactly three characteres")
		}
	}

	if utf8.RuneCountInString(cleanCurrency) != 3 {
		return Money{}, errors.New("currency must have 3 characteres")
	}

	if amount < 0 {
		return Money{}, errors.New("amount must be greater than zero")
	}
	return Money{Amount: amount, Currency: cleanCurrency}, nil
}

func NewWallet(id string, currency string, balance int64) (*Wallet, error) {
	cleanCurrency := strings.TrimSpace(strings.ToUpper(currency))

	for i := 0; i < len(cleanCurrency); i++ {
		c := cleanCurrency[i]
		if c < 'A' || c > 'Z' {
			return nil, errors.New("currency must have exactly three characteres")
		}
	}

	if id == "" {
		return nil, errors.New("id cannot be empty")
	}

	if utf8.RuneCountInString(cleanCurrency) != 3 {
		return nil, errors.New("currency must have 3 characteres")
	}

	if balance < 0 {
		return nil, errors.New("balance cannot be negative")
	}

	now := time.Now().UTC()
	return &Wallet{
		ID:        id,
		Currency:  cleanCurrency,
		Balance:   balance,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func NewUser(id string, fullName string, email string) (*User, error) {
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}

	cleanEmail, err := validateEmail(email)
	if err != nil {
		return nil, err
	}

	cleanName := strings.TrimSpace(fullName)

	if utf8.RuneCountInString(cleanName) <= 1 || utf8.RuneCountInString(cleanName) >= 121 {
		return nil, errors.New("name cannot have less than two characteres and greater than 120 characteres")
	}

	now := time.Now().UTC()
	return &User{
		ID:        id,
		FullName:  cleanName,
		Email:     cleanEmail,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (w *Wallet) Credit(amount Money) error {
	if w == nil {
		return errors.New("wallet cannot be nil")
	}

	if amount.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	if amount.Currency != w.Currency {
		return errors.New("amount currency cannot different than wallet currency")
	}

	w.Balance += amount.Amount
	w.UpdatedAt = time.Now().UTC()
	w.history = append(w.history, Transaction{
		ID:        fmt.Sprintf("%s-tx-%d", w.ID, len(w.history)+1),
		Type:      TransactionCredit,
		Amount:    amount,
		CreatedAt: time.Now().UTC(),
	})

	return nil
}

func (w *Wallet) Debit(amount Money) error {
	if w == nil {
		return errors.New("wallet cannot be nil")
	}

	if amount.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	if amount.Currency != w.Currency {
		return errors.New("amount currency cannot different than wallet currency")
	}

	if w.Balance < amount.Amount {
		return errors.New("insuficient value")
	}

	w.Balance -= amount.Amount
	w.UpdatedAt = time.Now().UTC()
	w.history = append(w.history, Transaction{
		ID:        fmt.Sprintf("%s-tx-%d", w.ID, len(w.history)+1),
		Type:      TransactionDebit,
		Amount:    amount,
		CreatedAt: time.Now().UTC(),
	})

	return nil
}

func Transfer(from, to *Wallet, amount Money) error {
	if from == nil {
		return errors.New("from cannot be nil")
	}

	if to == nil {
		return errors.New("to cannot be nil")
	}

	if from == to || from.ID == to.ID {
		return errors.New("from cannot be the same as to")
	}

	if amount.Amount <= 0 {
		return errors.New("amount cannot be greater than zero")
	}

	if from.Currency != amount.Currency {
		return errors.New("from currency cannot be different than amount currency")
	}

	if to.Currency != amount.Currency {
		return errors.New("to currency cannot be different than amount currency")
	}

	if from.Balance < amount.Amount {
		return errors.New("insufficient balance")
	}

	now := time.Now().UTC()
	from.Balance -= amount.Amount
	from.UpdatedAt = now
	from.history = append(from.history, Transaction{
		ID:        fmt.Sprintf("%s-tx-%d", from.ID, len(from.history)+1),
		Type:      TransactionTransferOut,
		Amount:    amount,
		CreatedAt: now,
	})

	to.Balance += amount.Amount
	to.UpdatedAt = now
	to.history = append(to.history, Transaction{
		ID:        fmt.Sprintf("%s-tx-%d", to.ID, len(to.history)+1),
		Type:      TransactionTransferIn,
		Amount:    amount,
		CreatedAt: now,
	})

	return nil
}

type UpdateUserInput struct {
	Email    *string
	FullName *string
}

func (u *User) ApplyUpdate(input UpdateUserInput) error {
	if u == nil {
		return errors.New("user cannot be nil")
	}

	if input.FullName != nil {
		cleanName := strings.TrimSpace(*input.FullName)
		nameLength := utf8.RuneCountInString(cleanName)
		if nameLength <= 1 || nameLength >= 121 {
			return errors.New("name cannot have less than two characteres and greater than 120 characteres")
		}
	}

	if input.Email != nil {
		if _, err := validateEmail(*input.Email); err != nil {
			return err
		}
	}

	if input.FullName != nil {
		u.FullName = strings.TrimSpace(*input.FullName)
		u.UpdatedAt = time.Now().UTC()
	}

	if input.Email != nil {
		cleanEmail, _ := validateEmail(*input.Email)
		u.Email = cleanEmail
		u.UpdatedAt = time.Now().UTC()
	}

	return nil
}

func validateEmail(email string) (string, error) {
	cleanEmail := strings.TrimSpace(email)
	if cleanEmail == "" {
		return "", errors.New("email cannot be empty")
	}

	addr, err := mail.ParseAddress(cleanEmail)
	if err != nil || !strings.EqualFold(addr.Address, cleanEmail) {
		return "", errors.New("email cannot be empty or invalid")
	}

	at := strings.LastIndex(addr.Address, "@")
	if at <= 0 || at == len(addr.Address)-1 {
		return "", errors.New("email cannot be empty or invalid")
	}

	domain := addr.Address[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", errors.New("email cannot be empty or invalid")
	}

	return addr.Address, nil
}
