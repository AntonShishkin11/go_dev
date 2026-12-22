package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func (s *Store) LoadBudgets(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("cannot read budgets: %w", err)
	}

	var loaded []Budget
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("cannot parse budgets JSON: %w", err)
	}
	if loaded == nil {
		return errors.New("budgets JSON must be an array")
	}

	// Проверяем весь список до изменения хранилища.
	for i, b := range loaded {
		if err := b.Validate(); err != nil {
			return fmt.Errorf("invalid budget %d: %w", i+1, err)
		}
	}

	for _, b := range loaded {
		if err := s.SetBudget(b); err != nil {
			return err
		}
	}

	return nil
}
