package domain

import (
	"errors"
	"math"
	"strings"
	"time"
)

type Validatable interface {
	Validate() error
}

func (tx Transaction) Validate() error {
	if tx.Amount <= 0 || math.IsNaN(tx.Amount) || math.IsInf(tx.Amount, 0) {
		return errors.New("transaction amount must be positive and finite")
	}
	if tx.Amount >= 1e12 || math.Round(tx.Amount*100)/100 != tx.Amount {
		return errors.New("transaction amount must fit NUMERIC(14,2)")
	}
	if tx.Date != "" {
		if _, err := time.Parse("2006-01-02", tx.Date); err != nil {
			return errors.New("transaction date must be YYYY-MM-DD")
		}
	}
	if strings.TrimSpace(tx.Category) == "" {
		return errors.New("transaction category must not be empty")
	}
	return nil
}

func (b Budget) Validate() error {
	if b.Limit <= 0 || math.IsNaN(b.Limit) || math.IsInf(b.Limit, 0) {
		return errors.New("budget limit must be positive and finite")
	}
	if b.Limit >= 1e12 || math.Round(b.Limit*100)/100 != b.Limit {
		return errors.New("budget limit must fit NUMERIC(14,2)")
	}
	if strings.TrimSpace(b.Category) == "" {
		return errors.New("budget category must not be empty")
	}
	return nil
}

func CheckValid(v Validatable) error {
	return v.Validate()
}

func ValidateReportPeriod(from, to string) error {
	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return errors.New("from must be YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", to)
	if err != nil {
		return errors.New("to must be YYYY-MM-DD")
	}
	if end.Before(start) {
		return errors.New("from must not be after to")
	}
	return nil
}

