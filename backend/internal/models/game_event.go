package models

import "time"

// GameEventStatus adalah status publikasi event game.
type GameEventStatus string

const (
	GameEventStatusDraft     GameEventStatus = "draft"
	GameEventStatusPublished GameEventStatus = "published"
	GameEventStatusArchived  GameEventStatus = "archived"
)

// GameEvent adalah event game yang dikelola admin dan ditampilkan publik
// saat status published dan berada dalam periode aktif.
type GameEvent struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Title          string    `gorm:"size:200;not null" json:"title"`
	Slug           string    `gorm:"size:220;uniqueIndex;not null" json:"slug"`
	Description    string    `gorm:"type:text" json:"description"`
	BannerImageURL string    `gorm:"type:text" json:"banner_image_url"`
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	Status         string    `gorm:"size:20;not null;default:draft;index" json:"status"`
	SortOrder      int       `gorm:"not null;default:0" json:"sort_order"`
	Games          []Game    `gorm:"many2many:game_event_games;" json:"games,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// GameEventGame adalah relasi many-to-many antara GameEvent dan Game.
type GameEventGame struct {
	GameEventID uint `gorm:"primaryKey;not null" json:"game_event_id"`
	GameID      uint `gorm:"primaryKey;not null" json:"game_id"`
}

func (GameEventGame) TableName() string { return "game_event_games" }

// IsActive mengembalikan true bila event published dan sekarang berada
// di dalam periode [StartDate, EndDate] (batas inklusif).
func (e *GameEvent) IsActive(now time.Time) bool {
	return e.Status == string(GameEventStatusPublished) &&
		!now.Before(e.StartDate) && !now.After(e.EndDate)
}

// SeasonalSaleDiscountType adalah tipe diskon promosi musiman.
type SeasonalSaleDiscountType string

const (
	SeasonalSaleDiscountTypePercentage SeasonalSaleDiscountType = "percentage"
	SeasonalSaleDiscountTypeFixed      SeasonalSaleDiscountType = "fixed"
)

// SeasonalSaleStatus adalah status promosi musiman.
type SeasonalSaleStatus string

const (
	SeasonalSaleStatusDraft     SeasonalSaleStatus = "draft"
	SeasonalSaleStatusPublished SeasonalSaleStatus = "published"
	SeasonalSaleStatusArchived  SeasonalSaleStatus = "archived"
)

// SeasonalSale adalah promosi diskon dalam periode tertentu yang berlaku
// untuk daftar game yang ditentukan.
type SeasonalSale struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	Name              string    `gorm:"size:200;not null" json:"name"`
	Slug              string    `gorm:"size:220;uniqueIndex;not null" json:"slug"`
	Description       string    `gorm:"type:text" json:"description"`
	BannerImageURL    string    `gorm:"type:text" json:"banner_image_url"`
	StartsAt          time.Time `json:"starts_at"`
	EndsAt            time.Time `json:"ends_at"`
	Status            string    `gorm:"size:20;not null;default:draft;index" json:"status"`
	DiscountType      string    `gorm:"size:20;not null" json:"discount_type"` // percentage | fixed
	DiscountValue     uint64    `gorm:"not null;default:0" json:"discount_value"`
	MaxDiscountAmount uint64    `gorm:"not null;default:0" json:"max_discount_amount"` // 0 = tanpa batas (percentage)
	SortOrder         int       `gorm:"not null;default:0" json:"sort_order"`
	Games             []Game    `gorm:"many2many:seasonal_sale_games;" json:"games,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// SeasonalSaleGame adalah relasi many-to-many antara SeasonalSale dan Game.
type SeasonalSaleGame struct {
	SeasonalSaleID uint `gorm:"primaryKey;not null" json:"seasonal_sale_id"`
	GameID         uint `gorm:"primaryKey;not null" json:"game_id"`
}

func (SeasonalSaleGame) TableName() string { return "seasonal_sale_games" }

// IsActive mengembalikan true bila promosi published dan sekarang berada
// di dalam periode [StartsAt, EndsAt] (batas inklusif).
func (s *SeasonalSale) IsActive(now time.Time) bool {
	return s.Status == string(SeasonalSaleStatusPublished) &&
		!now.Before(s.StartsAt) && !now.After(s.EndsAt)
}

// SeasonalSaleSummary adalah ringkasan promosi yang disertakan pada respons
// game katalog/detail agar frontend dapat menampilkan label dan harga.
type SeasonalSaleSummary struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	DiscountType  string `json:"discount_type"`
	DiscountValue uint64 `json:"discount_value"`
}
