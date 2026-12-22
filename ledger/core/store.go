package ledger

import (
	"errors"
	"sort"
	"sync"
)

var ErrBudgetExceeded = errors.New("budget exceeded")

type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        string
}

type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

type Store struct {
	mu           sync.RWMutex
	transactions []Transaction
	budgets      map[string]Budget
}

func NewStore() *Store {
	return &Store{
		transactions: []Transaction{},
		budgets:      map[string]Budget{},
	}
}

func (s *Store) AddTransaction(tx Transaction) (Transaction, error) {
	if err := tx.Validate(); err != nil {
		return Transaction{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if budget, exists := s.budgets[tx.Category]; exists {
		total := tx.Amount
		for _, saved := range s.transactions {
			if saved.Category == tx.Category {
				total += saved.Amount
			}
		}

		if total > budget.Limit {
			return Transaction{}, ErrBudgetExceeded
		}
	}

	tx.ID = len(s.transactions) + 1
	s.transactions = append(s.transactions, tx)
	return tx, nil
}

func (s *Store) ListTransactions() []Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Transaction, len(s.transactions))
	copy(result, s.transactions)
	return result
}

func (s *Store) SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.budgets[b.Category] = b
	return nil
}

func (s *Store) ListBudgets() []Budget {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Budget, 0, len(s.budgets))
	for _, b := range s.budgets {
		result = append(result, b)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Category < result[j].Category
	})
	return result
}

func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.transactions = []Transaction{}
	s.budgets = map[string]Budget{}
}
