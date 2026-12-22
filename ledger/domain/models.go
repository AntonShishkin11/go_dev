package domain

import "errors"

var ErrBudgetExceeded = errors.New("budget exceeded")

type ValidationError struct {
	Err error
}

func (e *ValidationError) Error() string { return e.Err.Error() }
func (e *ValidationError) Unwrap() error { return e.Err }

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

type CategoryTotal struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
}

type ReportSummary struct {
	From       string          `json:"from"`
	To         string          `json:"to"`
	Total      float64         `json:"total"`
	Categories []CategoryTotal `json:"categories"`
}

type BulkImportError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

type BulkImportSummary struct {
	Accepted int64             `json:"accepted"`
	Rejected int64             `json:"rejected"`
	Errors   []BulkImportError `json:"errors"`
}
