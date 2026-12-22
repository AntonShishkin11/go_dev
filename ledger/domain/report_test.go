package domain

import (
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

