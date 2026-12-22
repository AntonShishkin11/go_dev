package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type Budget struct {
	Category string  `json:"category"`
	Limit    float64 `json:"limit"`
}

var budgets = map[string]Budget{}

func SetBudget(b Budget) {
	budgets[b.Category] = b
}

func LoadBudgets(r io.Reader) error {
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

	for _, b := range loaded {
		SetBudget(b)
	}

	return nil
}
