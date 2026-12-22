package handlers

import (
	"testing"
	"time"
)

// Stage I — pengujian fungsi murni transisi status & kelayakan refund.
// Tidak menyentuh database; alur endpoint teruji lewat build + audit kode.

func TestValidTransactionTransition(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{StatusPending, StatusPaid, true},
		{StatusPending, StatusCancelled, true},
		{StatusPending, StatusFailed, true},
		{StatusPending, StatusExpired, true},
		{StatusPaid, StatusRefunded, true},
		{StatusPaid, StatusPending, false},
		{StatusPaid, StatusCancelled, false},
		{StatusPaid, StatusFailed, false},
		{StatusPaid, StatusExpired, false},
		{StatusRefunded, StatusPaid, false},
		{StatusCancelled, StatusPaid, false},
		{StatusFailed, StatusPending, false},
		{StatusExpired, StatusPending, false},
		{StatusPending, StatusRefunded, false},
		{StatusPending, StatusPending, false},
	}
	for _, tc := range cases {
		if got := validTransactionTransition(tc.from, tc.to); got != tc.want {
			t.Errorf("validTransactionTransition(%q -> %q) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestEvaluateRefundEligibility(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	recent := now.AddDate(0, 0, -3)
	old := now.AddDate(0, 0, -20)
	underTwoHours := 90
	overTwoHours := 180

	cases := []struct {
		name       string
		purchaseAt time.Time
		playtime   *int
		want       string
	}{
		{"in window, playtime unverified", recent, nil, "unverified"},
		{"out of window, playtime unverified", old, nil, "manual_review"},
		{"in window, playtime under 2h", recent, &underTwoHours, "eligible"},
		{"in window, playtime over 2h", recent, &overTwoHours, "ineligible"},
		{"out of window, playtime under 2h", old, &underTwoHours, "manual_review"},
	}
	for _, tc := range cases {
		result, notes := evaluateRefundEligibility(tc.purchaseAt, now, tc.playtime, 14, 120)
		if result != tc.want {
			t.Errorf("%s: result = %q, want %q (notes: %s)", tc.name, result, tc.want, notes)
		}
		if notes == "" {
			t.Errorf("%s: notes kosong", tc.name)
		}
	}
}

func TestRefundPolicyDefaults(t *testing.T) {
	t.Setenv("REFUND_WINDOW_DAYS", "")
	t.Setenv("REFUND_MAX_PLAYTIME_MINUTES", "")
	days, minutes := refundPolicy()
	if days != 14 || minutes != 120 {
		t.Errorf("defaults = %d hari/%d menit, want 14/120", days, minutes)
	}

	t.Setenv("REFUND_WINDOW_DAYS", "30")
	t.Setenv("REFUND_MAX_PLAYTIME_MINUTES", "90")
	days, minutes = refundPolicy()
	if days != 30 || minutes != 90 {
		t.Errorf("env override = %d hari/%d menit, want 30/90", days, minutes)
	}
}
