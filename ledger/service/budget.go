package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/AntonShishkin11/go_dev/ledger/domain"
)

// LoadBudgets сохраняет сценарий загрузки учебного JSON из ДЗ 3.
func (s *Ledger) LoadBudgets(ctx context.Context, r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil { return fmt.Errorf("cannot read budgets: %w", err) }
	var loaded []domain.Budget
	if err := json.Unmarshal(data, &loaded); err != nil { return fmt.Errorf("cannot parse budgets JSON: %w", err) }
	if loaded == nil { return errors.New("budgets JSON must be an array") }
	for i, b := range loaded {
		if err := b.Validate(); err != nil { return fmt.Errorf("invalid budget %d: %w", i+1, err) }
	}
	for _, b := range loaded {
		if err := s.SetBudget(ctx, b); err != nil { return err }
	}
	return nil
}
