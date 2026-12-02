package service

import (
	"testing"
	"time"
)

func TestParseRange(t *testing.T) {
	now := time.Date(2026, 10, 10, 15, 0, 0, 0, wib)

	t.Run("default awal bulan sampai hari ini", func(t *testing.T) {
		from, to, p, err := ParseRange("", "", now)
		if err != nil {
			t.Fatal(err)
		}
		if p.From != "2026-10-01" || p.To != "2026-10-10" {
			t.Fatalf("period = %+v", p)
		}
		if !from.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, wib)) ||
			!to.Equal(time.Date(2026, 10, 11, 0, 0, 0, 0, wib)) {
			t.Fatalf("from=%v to=%v", from, to)
		}
	})

	t.Run("to inklusif", func(t *testing.T) {
		_, to, _, err := ParseRange("2026-10-01", "2026-10-01", now)
		if err != nil {
			t.Fatal(err)
		}
		if !to.Equal(time.Date(2026, 10, 2, 0, 0, 0, 0, wib)) {
			t.Fatalf("to = %v", to)
		}
	})

	bad := []struct{ name, from, to string }{
		{"format from salah", "10-10-2026", ""},
		{"format to salah", "2026-10-01", "abc"},
		{"to sebelum from", "2026-10-10", "2026-10-01"},
		{"terlalu panjang", "2024-01-01", "2026-10-10"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, err := ParseRange(tc.from, tc.to, now); err == nil {
				t.Fatal("harusnya error")
			}
		})
	}
}
