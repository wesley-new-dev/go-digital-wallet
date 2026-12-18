package domain

import "time"

type TransactionType string

const (
	TransactionCredit      TransactionType = "CREDIT"
	TransactionDebit       TransactionType = "DEBIT"
	TransactionTransferIn  TransactionType = "TRANSFER_IN"
	TransactionTransferOut TransactionType = "TRANSFER_OUT"
)

type Transaction struct {
	ID        string
	Type      TransactionType
	Amount    Money
	CreatedAt time.Time
}

func (w *Wallet) Transactions() []Transaction {
	if w == nil || len(w.history) == 0 {
		return []Transaction{}
	}

	out := make([]Transaction, len(w.history))
	copy(out, w.history)
	return out
}

func (w *Wallet) RecentTransactions(limit int) []Transaction {
	if w == nil || limit <= 0 || len(w.history) == 0 {
		return []Transaction{}
	}

	if limit > len(w.history) {
		limit = len(w.history)
	}

	start := len(w.history) - limit
	out := make([]Transaction, limit)
	copy(out, w.history[start:])
	return out
}

func (w *Wallet) TransactionsByType(txType TransactionType) []Transaction {
	if w == nil || len(w.history) == 0 {
		return []Transaction{}
	}

	out := make([]Transaction, 0)
	for _, tx := range w.history {
		if tx.Type == txType {
			out = append(out, tx)
		}
	}

	return out
}

func (w *Wallet) SummaryByType() map[TransactionType]int64 {
	summary := make(map[TransactionType]int64)
	if w == nil || len(w.history) == 0 {
		return summary
	}

	for _, tx := range w.history {
		summary[tx.Type] += tx.Amount.Amount
	}

	return summary
}
