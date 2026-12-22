package handlers

import (
	"testing"
	"time"

	"ecommerce-backend/internal/models"
)

// Pengujian voucher murni tanpa database: matematika diskon, validasi
// jendela/syarat, normalisasi kode, dan alokasi diskon per item.

func baseVoucher() *models.Voucher {
	return &models.Voucher{
		Code:          "GS10",
		DiscountType:  VoucherTypeNominal,
		DiscountValue: 10000,
		IsActive:      true,
		Scope:         VoucherScopeAll,
	}
}

func TestComputeVoucherDiscountNominal(t *testing.T) {
	v := baseVoucher()
	if got := computeVoucherDiscount(v, 85000); got != 10000 {
		t.Fatalf("nominal: got %d want 10000", got)
	}
	// Diskon tidak boleh melebihi subtotal yang memenuhi syarat.
	if got := computeVoucherDiscount(v, 7000); got != 7000 {
		t.Fatalf("nominal clamp: got %d want 7000", got)
	}
}

func TestComputeVoucherDiscountPercentage(t *testing.T) {
	v := baseVoucher()
	v.DiscountType = VoucherTypePercentage
	v.DiscountValue = 20
	if got := computeVoucherDiscount(v, 150000); got != 30000 {
		t.Fatalf("percentage: got %d want 30000", got)
	}
	// Pembulatan ke bawah untuk persentase.
	if got := computeVoucherDiscount(v, 99999); got != 19999 {
		t.Fatalf("percentage floor: got %d want 19999", got)
	}
}

func TestComputeVoucherDiscountMaxCap(t *testing.T) {
	v := baseVoucher()
	v.DiscountType = VoucherTypePercentage
	v.DiscountValue = 50
	v.MaxDiscountAmount = 25000
	if got := computeVoucherDiscount(v, 100000); got != 25000 {
		t.Fatalf("max cap: got %d want 25000", got)
	}
}

func TestValidateVoucherUsable(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	cases := []struct {
		name     string
		mutate   func(v *models.Voucher)
		eligible uint64
		wantBad  bool
	}{
		{"valid", func(v *models.Voucher) {}, 50000, false},
		{"inactive", func(v *models.Voucher) { v.IsActive = false }, 50000, true},
		{"expired", func(v *models.Voucher) { v.EndsAt = &past }, 50000, true},
		{"not_started", func(v *models.Voucher) { v.StartsAt = &future }, 50000, true},
		{"ends_at_exact_now_valid", func(v *models.Voucher) { v.EndsAt = &now }, 50000, false},
		{"min_spend_unmet", func(v *models.Voucher) { v.MinimumSpend = 60000 }, 50000, true},
		{"min_spend_met_exact", func(v *models.Voucher) { v.MinimumSpend = 50000 }, 50000, false},
		{"no_eligible", func(v *models.Voucher) {}, 0, true},
		{"percentage_over_100", func(v *models.Voucher) {
			v.DiscountType = VoucherTypePercentage
			v.DiscountValue = 101
		}, 50000, true},
		{"nominal_zero", func(v *models.Voucher) { v.DiscountValue = 0 }, 50000, true},
	}
	for _, tc := range cases {
		v := baseVoucher()
		tc.mutate(v)
		message := validateVoucherUsable(v, tc.eligible, now)
		if tc.wantBad && message == "" {
			t.Errorf("%s: expected rejection, got valid", tc.name)
		}
		if !tc.wantBad && message != "" {
			t.Errorf("%s: expected valid, got %q", tc.name, message)
		}
	}
}

func TestAllocateVoucherDiscountExactSum(t *testing.T) {
	cases := []struct {
		name      string
		discount  uint64
		subtotals []uint64
		wantTotal uint64
	}{
		{"single", 10000, []uint64{50000}, 10000},
		{"even", 10000, []uint64{50000, 50000}, 10000},
		{"remainder", 1000, []uint64{33333, 33333, 33334}, 1000},
		{"small_discount_many_items", 7, []uint64{10000, 10000, 10000, 10000, 10000}, 7},
		{"with_ineligible_zero", 5000, []uint64{0, 30000, 20000}, 5000},
		{"full_discount", 50000, []uint64{20000, 30000}, 50000},
	}
	for _, tc := range cases {
		got := allocateVoucherDiscount(tc.discount, tc.subtotals)
		var sum uint64
		for i, amount := range got {
			sum += amount
			if tc.subtotals[i] == 0 && amount != 0 {
				t.Errorf("%s: ineligible item %d received allocation %d", tc.name, i, amount)
			}
			if amount > tc.subtotals[i] {
				t.Errorf("%s: allocation %d exceeds subtotal %d at item %d", tc.name, amount, tc.subtotals[i], i)
			}
		}
		if sum != tc.wantTotal {
			t.Errorf("%s: allocation sum got %d want %d (allocations=%v)", tc.name, sum, tc.wantTotal, got)
		}
	}
}

func TestAllocateVoucherDiscountDeterministic(t *testing.T) {
	subtotals := []uint64{33333, 33333, 33334}
	first := allocateVoucherDiscount(1000, subtotals)
	for i := 0; i < 5; i++ {
		again := allocateVoucherDiscount(1000, subtotals)
		for j := range first {
			if first[j] != again[j] {
				t.Fatalf("non-deterministic allocation: %v vs %v", first, again)
			}
		}
	}
}

func TestNormalizeAndValidateVoucherCode(t *testing.T) {
	if got := normalizeVoucherCode("  gs-promo10 "); got != "GS-PROMO10" {
		t.Fatalf("normalize: got %q", got)
	}
	if !isValidVoucherCode("GS-PROMO10") {
		t.Fatal("expected GS-PROMO10 valid")
	}
	if isValidVoucherCode("GS PROMO") {
		t.Fatal("expected code with space invalid")
	}
	if isValidVoucherCode("") {
		t.Fatal("expected empty code invalid")
	}
}

func TestValidateVoucherInput(t *testing.T) {
	valid := &voucherInput{
		Code: " promo10 ", DiscountType: VoucherTypePercentage, DiscountValue: 10, Scope: VoucherScopeAll,
	}
	if message := validateVoucherInput(valid); message != "" {
		t.Fatalf("valid input rejected: %q", message)
	}
	if valid.Code != "PROMO10" {
		t.Fatalf("code not normalized: %q", valid.Code)
	}

	invalid := []*voucherInput{
		{Code: "X1", DiscountType: VoucherTypePercentage, DiscountValue: 101},
		{Code: "X2", DiscountType: VoucherTypeNominal, DiscountValue: 0},
		{Code: "X3", DiscountType: "points", DiscountValue: 10},
		{Code: "X4", DiscountType: VoucherTypeNominal, DiscountValue: 1000, Scope: VoucherScopeGames},
		{Code: "X5", DiscountType: VoucherTypeNominal, DiscountValue: 1000, Scope: VoucherScopeCategories},
	}
	for i, input := range invalid {
		if message := validateVoucherInput(input); message == "" {
			t.Errorf("invalid case %d accepted", i)
		}
	}

	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	badWindow := &voucherInput{
		Code: "X6", DiscountType: VoucherTypeNominal, DiscountValue: 1000,
		StartsAt: &now, EndsAt: &now,
	}
	if message := validateVoucherInput(badWindow); message == "" {
		t.Fatal("expected zero-length window rejected")
	}
}

func TestVoucherNetItemAmount(t *testing.T) {
	allocations := map[uint]uint64{11: 5000, 12: 15000}
	if got := voucherNetItemAmount(50000, allocations, 11); got != 45000 {
		t.Fatalf("net item: got %d want 45000", got)
	}
	if got := voucherNetItemAmount(15000, allocations, 12); got != 0 {
		t.Fatalf("fully discounted item: got %d want 0", got)
	}
	if got := voucherNetItemAmount(20000, allocations, 99); got != 20000 {
		t.Fatalf("no allocation: got %d want 20000", got)
	}
}

func TestParseVoucherAllocation(t *testing.T) {
	raw := `[{"item_id":11,"discount_amount":5000},{"item_id":12,"discount_amount":3000}]`
	parsed := parseVoucherAllocation(raw)
	if parsed[11] != 5000 || parsed[12] != 3000 {
		t.Fatalf("unexpected parse result: %v", parsed)
	}
	if got := parseVoucherAllocation(""); len(got) != 0 {
		t.Fatalf("empty allocation should parse empty, got %v", got)
	}
	if got := parseVoucherAllocation("not-json"); len(got) != 0 {
		t.Fatalf("invalid allocation should parse empty, got %v", got)
	}
}
