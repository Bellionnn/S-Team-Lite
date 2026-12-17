package models

import "time"

const (
	GameContentTypeFull = "full"
	GameContentTypeDemo = "demo"
)

type Game struct {
	ID               uint              `gorm:"primaryKey" json:"id"`
	Name             string            `gorm:"size:200;not null" json:"name"`
	Slug             string            `gorm:"size:220;uniqueIndex;not null" json:"slug"`
	ShortDescription string            `gorm:"size:500" json:"short_description"`
	Description      string            `gorm:"type:text" json:"description"`
	Developer        string            `gorm:"size:150" json:"developer"`
	Publisher        string            `gorm:"size:150" json:"publisher"`
	ReleaseDate      *time.Time        `json:"release_date"`
	Price            uint64            `gorm:"not null;default:0" json:"price"`
	DiscountPrice    uint64            `gorm:"not null;default:0" json:"discount_price"`
	Currency         string            `gorm:"size:3;not null;default:IDR" json:"currency"`
	IsFree           bool              `gorm:"not null;default:false" json:"is_free"`
	Status           string            `gorm:"size:20;not null;default:draft;index" json:"status"`
	IsFeatured       bool              `gorm:"not null;default:false;index" json:"is_featured"`
	ContentType      string            `gorm:"size:20;not null;default:full;index" json:"content_type"`
	BaseGameID       *uint             `gorm:"uniqueIndex" json:"base_game_id"`
	BaseGame         *Game             `gorm:"foreignKey:BaseGameID" json:"base_game,omitempty"`
	CoverImageURL    string            `gorm:"type:text" json:"cover_image_url"`
	HeaderImageURL   string            `gorm:"type:text" json:"header_image_url"`
	Platforms        []string          `gorm:"serializer:json;type:json" json:"platforms"`
	RatingAverage    float64           `gorm:"not null;default:0" json:"rating_average"`
	RatingCount      uint              `gorm:"not null;default:0" json:"rating_count"`
	Genres           []Genre           `gorm:"many2many:game_genres;" json:"genres,omitempty"`
	Tags             []Tag             `gorm:"many2many:game_tags;" json:"tags,omitempty"`
	Media            []GameMedia       `gorm:"foreignKey:GameID" json:"media,omitempty"`
	Requirements     []GameRequirement `gorm:"foreignKey:GameID" json:"requirements,omitempty"`
	IsOwned          bool              `gorm:"-" json:"is_owned,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`

	// Informasi Demo yang tersedia untuk game utama (diisi oleh handler publik).
	// Tidak disimpan ke database.
	DemoAvailable bool   `gorm:"-" json:"demo_available,omitempty"`
	DemoID        *uint  `gorm:"-" json:"demo_id,omitempty"`
	DemoSlug      string `gorm:"-" json:"demo_slug,omitempty"`
	DemoName      string `gorm:"-" json:"demo_name,omitempty"`
	DemoOwned     bool   `gorm:"-" json:"demo_owned,omitempty"`

	// Harga efektif yang dibeli pelanggan (diisi oleh handler publik).
	// Tidak disimpan ke database.
	EffectivePrice     uint64 `gorm:"-" json:"effective_price"`
	BasePrice          uint64 `gorm:"-" json:"base_price"`
	SaleDiscountAmount uint64 `gorm:"-" json:"sale_discount_amount"`
	SaleDiscountType   string `gorm:"-" json:"sale_discount_type,omitempty"`
	SeasonalSaleID     *uint  `gorm:"-" json:"seasonal_sale_id,omitempty"`
	SeasonalSaleSlug   string `gorm:"-" json:"seasonal_sale_slug,omitempty"`
	SeasonalSaleName   string `gorm:"-" json:"seasonal_sale_name,omitempty"`
}

// IsDemo menandai Game yang berperan sebagai Demo.
func (g *Game) IsDemo() bool {
	return g.ContentType == GameContentTypeDemo
}

// GameReview menyimpan rating dan ulasan pengguna untuk sebuah game.
type GameReview struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	GameID     uint      `gorm:"not null;uniqueIndex:idx_game_reviews_user_game" json:"game_id"`
	UserID     uint      `gorm:"not null;uniqueIndex:idx_game_reviews_user_game" json:"user_id"`
	Rating     uint8     `gorm:"not null" json:"rating"`
	ReviewText string    `gorm:"type:text;not null" json:"review_text"`
	User       User      `gorm:"foreignKey:UserID" json:"-"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
