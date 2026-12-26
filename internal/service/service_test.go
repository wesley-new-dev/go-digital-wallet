package service

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"wallet/internal/domain"
)

type fakeWalletRepository struct {
	wallets           map[string]*domain.Wallet
	findErr           error
	saveTransferErr   error
	findByIDCalls     int
	saveTransferCalls int
}

func (f *fakeWalletRepository) FindByID(id string) (*domain.Wallet, error) {
	f.findByIDCalls++
	if f.findErr != nil {
		return nil, f.findErr
	}
	wallet, ok := f.wallets[id]
	if !ok {
		return nil, fmt.Errorf("find wallet %s: %w", id, domain.ErrWalletNotFound)
	}
	return wallet.Clone(), nil
}

func (f *fakeWalletRepository) SaveTransfer(from, to *domain.Wallet) error {
	f.saveTransferCalls++
	if f.saveTransferErr != nil {
		return f.saveTransferErr
	}
	f.wallets[from.ID] = from.Clone()
	f.wallets[to.ID] = to.Clone()
	return nil
}

type fakeIdempotencyStore struct {
	entries            map[string]string
	getCalls           int
	registerIfNewCalls int
	registerErr        error
}

type fakeTransferEventPublisher struct {
	events []TransferEvent
	err    error
}

func (f *fakeTransferEventPublisher) PublishTransfer(event TransferEvent) error {
	f.events = append(f.events, event)
	return f.err
}

func (f *fakeIdempotencyStore) Get(key string) (string, bool) {
	f.getCalls++
	txID, ok := f.entries[key]
	return txID, ok
}

func (f *fakeIdempotencyStore) RegisterIfNew(key, txID string) (bool, string, error) {
	f.registerIfNewCalls++
	if f.registerErr != nil {
		return false, "", f.registerErr
	}
	if existingTxID, ok := f.entries[key]; ok {
		return true, existingTxID, nil
	}
	f.entries[key] = txID
	return false, txID, nil
}

func newTestTransferService(t *testing.T, fromBalance int64, saveErr error) (*TransferService, *fakeWalletRepository, *fakeIdempotencyStore) {
	t.Helper()

	from, err := domain.NewWallet("from", "BRL", fromBalance)
	if err != nil {
		t.Fatalf("NewWallet(from) error = %v", err)
	}
	to, err := domain.NewWallet("to", "BRL", 20)
	if err != nil {
		t.Fatalf("NewWallet(to) error = %v", err)
	}
	wallets := &fakeWalletRepository{
		wallets: map[string]*domain.Wallet{
			from.ID: from,
			to.ID:   to,
		},
		saveTransferErr: saveErr,
	}
	store := &fakeIdempotencyStore{entries: make(map[string]string)}
	service, err := NewTransferService(wallets, store)
	if err != nil {
		t.Fatalf("NewTransferService() error = %v", err)
	}
	return service, wallets, store
}

func validTransferInput() TransferInput {
	return TransferInput{
		FromWalletID:   "from",
		ToWalletID:     "to",
		Amount:         30,
		Currency:       "BRL",
		IdempotencyKey: "request-1",
	}
}

func TestExecuteTransferSucceeds(t *testing.T) {
	service, wallets, store := newTestTransferService(t, 100, nil)
	publisher := &fakeTransferEventPublisher{}
	service.SetEventPublisher(publisher)

	output, err := service.ExecuteTransfer(validTransferInput())
	if err != nil {
		t.Fatalf("ExecuteTransfer() error = %v", err)
	}
	if output.TransactionID == "" {
		t.Fatal("TransactionID is empty")
	}
	if output.Replayed {
		t.Fatal("Replayed = true, want false")
	}
	if wallets.saveTransferCalls != 1 {
		t.Fatalf("SaveTransfer calls = %d, want 1", wallets.saveTransferCalls)
	}
	if store.registerIfNewCalls != 1 {
		t.Fatalf("RegisterIfNew calls = %d, want 1", store.registerIfNewCalls)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published events = %d, want 1", len(publisher.events))
	}
	event := publisher.events[0]
	if event.TransactionID != output.TransactionID ||
		event.FromWalletID != "from" ||
		event.ToWalletID != "to" ||
		event.Amount != 30 ||
		event.Currency != "BRL" {
		t.Fatalf("published event = %+v, want transaction %q, from, to, 30 BRL", event, output.TransactionID)
	}
	if event.OccurredAt.IsZero() {
		t.Fatal("published event OccurredAt is zero")
	}
}

func TestExecuteTransferReplaySkipsWalletOperations(t *testing.T) {
	service, wallets, store := newTestTransferService(t, 100, nil)
	publisher := &fakeTransferEventPublisher{}
	service.SetEventPublisher(publisher)
	input := validTransferInput()

	first, err := service.ExecuteTransfer(input)
	if err != nil {
		t.Fatalf("first ExecuteTransfer() error = %v", err)
	}
	findCallsAfterFirst := wallets.findByIDCalls
	saveCallsAfterFirst := wallets.saveTransferCalls
	registerCallsAfterFirst := store.registerIfNewCalls

	second, err := service.ExecuteTransfer(input)
	if err != nil {
		t.Fatalf("replayed ExecuteTransfer() error = %v", err)
	}
	if !second.Replayed {
		t.Fatal("replayed output Replayed = false, want true")
	}
	if second.TransactionID != first.TransactionID {
		t.Fatalf("replayed TransactionID = %q, want %q", second.TransactionID, first.TransactionID)
	}
	if wallets.findByIDCalls != findCallsAfterFirst {
		t.Fatalf("FindByID calls after replay = %d, want unchanged at %d", wallets.findByIDCalls, findCallsAfterFirst)
	}
	if wallets.saveTransferCalls != saveCallsAfterFirst {
		t.Fatalf("SaveTransfer calls after replay = %d, want unchanged at %d", wallets.saveTransferCalls, saveCallsAfterFirst)
	}
	if store.registerIfNewCalls != registerCallsAfterFirst {
		t.Fatalf("RegisterIfNew calls after replay = %d, want unchanged at %d", store.registerIfNewCalls, registerCallsAfterFirst)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("published events after replay = %d, want 1", len(publisher.events))
	}
}

func TestExecuteTransferFailuresDoNotPublish(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*TransferInput, *fakeWalletRepository)
		fromFunds int64
		saveErr   error
	}{
		{
			name:      "validation",
			fromFunds: 100,
			configure: func(input *TransferInput, _ *fakeWalletRepository) {
				input.FromWalletID = ""
			},
		},
		{
			name:      "find by ID",
			fromFunds: 100,
			configure: func(_ *TransferInput, wallets *fakeWalletRepository) {
				wallets.findErr = errors.New("database unavailable")
			},
		},
		{
			name:      "domain",
			fromFunds: 10,
		},
		{
			name:      "save transfer",
			fromFunds: 100,
			saveErr:   errors.New("database timeout"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transferService, wallets, _ := newTestTransferService(t, tt.fromFunds, tt.saveErr)
			publisher := &fakeTransferEventPublisher{}
			transferService.SetEventPublisher(publisher)

			input := validTransferInput()
			if tt.configure != nil {
				tt.configure(&input, wallets)
			}
			if _, err := transferService.ExecuteTransfer(input); err == nil {
				t.Fatal("ExecuteTransfer() error = nil, want failure")
			}
			if len(publisher.events) != 0 {
				t.Fatalf("published events = %d, want 0 after failed transfer", len(publisher.events))
			}
		})
	}
}

func TestExecuteTransferFindByIDFailureDoesNotSaveOrRegister(t *testing.T) {
	tests := []struct {
		name    string
		findErr error
	}{
		{name: "missing wallet"},
		{name: "database error", findErr: errors.New("database unavailable")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, wallets, store := newTestTransferService(t, 100, nil)
			if tt.findErr == nil {
				delete(wallets.wallets, "to")
			} else {
				wallets.findErr = tt.findErr
			}

			_, err := service.ExecuteTransfer(validTransferInput())
			if err == nil {
				t.Fatal("ExecuteTransfer() error = nil, want FindByID error")
			}
			if tt.name == "missing wallet" {
				if !errors.Is(err, domain.ErrWalletNotFound) {
					t.Fatalf("ExecuteTransfer() error = %v, want ErrWalletNotFound", err)
				}
				if !strings.Contains(err.Error(), "destination") || !strings.Contains(err.Error(), "to") {
					t.Fatalf("ExecuteTransfer() error = %v, want destination and wallet ID", err)
				}
			}
			if wallets.saveTransferCalls != 0 {
				t.Fatalf("SaveTransfer calls = %d, want 0", wallets.saveTransferCalls)
			}
			if store.registerIfNewCalls != 0 {
				t.Fatalf("RegisterIfNew calls = %d, want 0", store.registerIfNewCalls)
			}
		})
	}
}

func TestExecuteTransferDomainFailureDoesNotSaveOrRegister(t *testing.T) {
	service, wallets, store := newTestTransferService(t, 10, nil)
	input := validTransferInput()

	_, err := service.ExecuteTransfer(input)
	if err == nil {
		t.Fatal("ExecuteTransfer() error = nil, want insufficient-balance error")
	}
	var balanceErr *domain.InsufficientBalanceError
	if !errors.Is(err, domain.ErrInsufficientBalance) || !errors.As(err, &balanceErr) {
		t.Fatalf("ExecuteTransfer() error = %v, want typed insufficient-balance error", err)
	}
	if balanceErr.WalletID != "from" || balanceErr.Currency != "BRL" || balanceErr.Available != 10 || balanceErr.Required != 30 {
		t.Fatalf("ExecuteTransfer() balance error = %+v, want from/BRL/10/30", balanceErr)
	}
	if wallets.saveTransferCalls != 0 {
		t.Fatalf("SaveTransfer calls = %d, want 0", wallets.saveTransferCalls)
	}
	if store.registerIfNewCalls != 0 {
		t.Fatalf("RegisterIfNew calls = %d, want 0", store.registerIfNewCalls)
	}
}

func TestExecuteTransferValidationErrorsExposeField(t *testing.T) {
	tests := []struct {
		name  string
		field string
		edit  func(*TransferInput)
	}{
		{
			name:  "empty source wallet ID",
			field: "from_wallet_id",
			edit:  func(input *TransferInput) { input.FromWalletID = "" },
		},
		{
			name:  "empty idempotency key",
			field: "idempotency_key",
			edit:  func(input *TransferInput) { input.IdempotencyKey = "" },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _, _ := newTestTransferService(t, 100, nil)
			input := validTransferInput()
			tt.edit(&input)
			_, err := service.ExecuteTransfer(input)

			var validationErr *domain.ValidationError
			if !errors.As(err, &validationErr) || validationErr.Field != tt.field {
				t.Fatalf("ExecuteTransfer() error = %v, want ValidationError for %q", err, tt.field)
			}
		})
	}
}

func TestExecuteTransferSaveFailureDoesNotRegisterIdempotencyKey(t *testing.T) {
	saveErr := errors.New("database timeout")
	service, wallets, store := newTestTransferService(t, 100, saveErr)

	_, err := service.ExecuteTransfer(validTransferInput())
	if !errors.Is(err, saveErr) {
		t.Fatalf("ExecuteTransfer() error = %v, want %v", err, saveErr)
	}
	if errors.Is(err, domain.ErrInsufficientBalance) || errors.Is(err, domain.ErrWalletNotFound) {
		t.Fatalf("ExecuteTransfer() error = %v, unexpectedly matches a domain error", err)
	}
	if wallets.saveTransferCalls != 1 {
		t.Fatalf("SaveTransfer calls = %d, want 1", wallets.saveTransferCalls)
	}
	if store.registerIfNewCalls != 0 {
		t.Fatalf("RegisterIfNew calls = %d, want 0", store.registerIfNewCalls)
	}
	if _, ok := store.Get("request-1"); ok {
		t.Fatal("idempotency key registered after SaveTransfer failure")
	}
}

func TestNewTransferServiceRejectsNilDependencies(t *testing.T) {
	store := &fakeIdempotencyStore{entries: make(map[string]string)}
	wallets := &fakeWalletRepository{wallets: make(map[string]*domain.Wallet)}

	if _, err := NewTransferService(nil, store); err == nil {
		t.Fatal("NewTransferService(nil, store) error = nil, want validation error")
	}
	if _, err := NewTransferService(wallets, nil); err == nil {
		t.Fatal("NewTransferService(wallets, nil) error = nil, want validation error")
	}
}
