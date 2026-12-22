package ledger

import (
	"context"
	"testing"
)

func TestReportPeriod(t *testing.T) {
	cases := []struct {
		from    string
		to      string
		wantErr bool
	}{
		{"2026-12-01", "2026-12-31", false},
		{"2026-12-22", "2026-12-22", false},
		{"bad", "2026-12-31", true},
		{"2026-12-01", "", true},
		{"2026-12-31", "2026-12-01", true},
	}
	for _, tc := range cases {
		if err := ValidateReportPeriod(tc.from, tc.to); (err != nil) != tc.wantErr {
			t.Errorf("unexpected result for %q - %q: %v", tc.from, tc.to, err)
		}
	}
}

func TestMemoryReport(t *testing.T) {
	store := newTestStore(t)
	backend := MemoryBackend{Store: store}
	for _, tx := range []Transaction{
		{Amount: 100, Category: "Food", Date: "2026-12-20"},
		{Amount: 200, Category: "Food", Date: "2026-12-21"},
		{Amount: 50, Category: "Transport", Date: "2026-12-22"},
		{Amount: 900, Category: "Food", Date: "2026-12-01"},
	} {
		if _, err := store.AddTransaction(tx); err != nil {
			t.Fatal(err)
		}
	}
	report, err := backend.GetReportSummary(context.Background(), "2026-12-20", "2026-12-22")
	if err != nil || report.Total != 350 || len(report.Categories) != 2 || report.Categories[0].Amount != 300 {
		t.Fatalf("unexpected report: %+v, %v", report, err)
	}
}
