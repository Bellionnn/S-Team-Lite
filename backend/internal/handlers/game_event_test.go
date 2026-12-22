package handlers

import (
	"testing"
	"time"

	"ecommerce-backend/internal/models"
)

// Event active status tests.

func TestGameEventIsActive(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)

	cases := []struct {
		name  string
		event models.GameEvent
		want  bool
	}{
		{"published within period", models.GameEvent{Status: string(models.GameEventStatusPublished), StartDate: start, EndDate: end}, true},
		{"draft within period", models.GameEvent{Status: string(models.GameEventStatusDraft), StartDate: start, EndDate: end}, false},
		{"archived within period", models.GameEvent{Status: string(models.GameEventStatusArchived), StartDate: start, EndDate: end}, false},
		{"published before start", models.GameEvent{Status: string(models.GameEventStatusPublished), StartDate: now.Add(time.Hour), EndDate: now.Add(2 * time.Hour)}, false},
		{"published after end", models.GameEvent{Status: string(models.GameEventStatusPublished), StartDate: now.Add(-2 * time.Hour), EndDate: now.Add(-time.Hour)}, false},
		{"published exact end", models.GameEvent{Status: string(models.GameEventStatusPublished), StartDate: start, EndDate: now}, true},
	}
	for _, tc := range cases {
		if got := tc.event.IsActive(now); got != tc.want {
			t.Errorf("%s: IsActive = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// SeasonalSale active status tests.

func TestSeasonalSaleIsActive(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)

	cases := []struct {
		name string
		sale models.SeasonalSale
		want bool
	}{
		{"published within period", models.SeasonalSale{Status: string(models.SeasonalSaleStatusPublished), StartsAt: start, EndsAt: end}, true},
		{"draft within period", models.SeasonalSale{Status: string(models.SeasonalSaleStatusDraft), StartsAt: start, EndsAt: end}, false},
		{"published before start", models.SeasonalSale{Status: string(models.SeasonalSaleStatusPublished), StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}, false},
		{"published after end", models.SeasonalSale{Status: string(models.SeasonalSaleStatusPublished), StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour)}, false},
	}
	for _, tc := range cases {
		if got := tc.sale.IsActive(now); got != tc.want {
			t.Errorf("%s: IsActive = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Discount math: salePrice.

func TestSalePricePercentage(t *testing.T) {
	base := uint64(100000)
	s := &models.SeasonalSale{DiscountType: "percentage", DiscountValue: 20}
	if got := salePrice(base, s); got != 80000 {
		t.Fatalf("percentage 20%% of 100000: got %d want 80000", got)
	}
}

func TestSalePricePercentageMaxCap(t *testing.T) {
	base := uint64(100000)
	s := &models.SeasonalSale{DiscountType: "percentage", DiscountValue: 50, MaxDiscountAmount: 20000}
	if got := salePrice(base, s); got != 80000 {
		t.Fatalf("percentage cap: got %d want 80000", got)
	}
}

func TestSalePricePercentageNoNegative(t *testing.T) {
	base := uint64(100000)
	s := &models.SeasonalSale{DiscountType: "percentage", DiscountValue: 100}
	if got := salePrice(base, s); got != 0 {
		t.Fatalf("percentage 100%%: got %d want 0", got)
	}
}

func TestSalePriceFixed(t *testing.T) {
	base := uint64(100000)
	s := &models.SeasonalSale{DiscountType: "fixed", DiscountValue: 25000}
	if got := salePrice(base, s); got != 75000 {
		t.Fatalf("fixed 25000: got %d want 75000", got)
	}
}

func TestSalePriceFixedNotNegative(t *testing.T) {
	base := uint64(100000)
	s := &models.SeasonalSale{DiscountType: "fixed", DiscountValue: 200000}
	if got := salePrice(base, s); got != 0 {
		t.Fatalf("fixed exceeds base: got %d want 0", got)
	}
}

func TestSalePriceUnknownTypeReturnsBase(t *testing.T) {
	base := uint64(100000)
	s := &models.SeasonalSale{DiscountType: "bogus"}
	if got := salePrice(base, s); got != base {
		t.Fatalf("unknown type: got %d want %d", got, base)
	}
}

// effectiveGamePrice: free game is safe (no DB access).

func TestEffectiveGamePriceFree(t *testing.T) {
	game := &models.Game{ID: 1, Price: 100000, IsFree: true}
	if got := effectiveGamePrice(game, time.Now()); got != 0 {
		t.Fatalf("free game: got %d want 0", got)
	}
}

// validateSaleInput tests.

func TestValidateSaleInput(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)

	cases := []struct {
		name string
		args func() (string, string, string, uint64, uint64, time.Time, time.Time, string)
		want bool // true = valid
	}{
		{"valid percentage", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "percentage", 20, 0, start, end, "published"
		}, true},
		{"valid fixed", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "fixed", 25000, 0, start, end, "published"
		}, true},
		{"empty name", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "", "sale", "percentage", 20, 0, start, end, "published"
		}, false},
		{"empty slug", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "", "percentage", 20, 0, start, end, "published"
		}, false},
		{"bad slug chars", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "SALE!", "percentage", 20, 0, start, end, "published"
		}, false},
		{"ends before start", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "percentage", 20, 0, end, start, "published"
		}, false},
		{"percentage 0", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "percentage", 0, 0, start, end, "published"
		}, false},
		{"percentage 101", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "percentage", 101, 0, start, end, "published"
		}, false},
		{"fixed 0", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "fixed", 0, 0, start, end, "published"
		}, false},
		{"bad type", func() (string, string, string, uint64, uint64, time.Time, time.Time, string) {
			return "Sale", "sale", "bogus", 20, 0, start, end, "published"
		}, false},
	}
	for _, tc := range cases {
		n, sl, dt, dv, mda, st, en, stt := tc.args()
		_, status := validateSaleInput(n, sl, dt, dv, mda, st, en, stt)
		got := status == 0
		if got != tc.want {
			t.Errorf("%s: valid=%v want %v", tc.name, got, tc.want)
		}
	}
}

// validateEventInput tests.

func TestValidateEventInput(t *testing.T) {
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)

	cases := []struct {
		name string
		args func() (string, string, string, string, string, time.Time, time.Time, int)
		want bool
	}{
		{"valid", func() (string, string, string, string, string, time.Time, time.Time, int) {
			return "Event", "event", "desc", "", "draft", start, end, 0
		}, true},
		{"empty title", func() (string, string, string, string, string, time.Time, time.Time, int) {
			return "", "event", "desc", "", "draft", start, end, 0
		}, false},
		{"empty slug", func() (string, string, string, string, string, time.Time, time.Time, int) {
			return "Event", "", "desc", "", "draft", start, end, 0
		}, false},
		{"bad slug", func() (string, string, string, string, string, time.Time, time.Time, int) {
			return "Event", "EVENT", "desc", "", "draft", start, end, 0
		}, false},
		{"ends before start", func() (string, string, string, string, string, time.Time, time.Time, int) {
			return "Event", "event", "desc", "", "draft", end, start, 0
		}, false},
		{"bad status", func() (string, string, string, string, string, time.Time, time.Time, int) {
			return "Event", "event", "desc", "", "bogus", start, end, 0
		}, false},
	}
	for _, tc := range cases {
		tl, sl, ds, ban, stt, sd, ed, so := tc.args()
		_, status := validateEventInput(tl, sl, ds, ban, stt, sd, ed, so)
		got := status == 0
		if got != tc.want {
			t.Errorf("%s: valid=%v want %v", tc.name, got, tc.want)
		}
	}
}
