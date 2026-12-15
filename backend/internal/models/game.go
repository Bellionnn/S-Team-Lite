package models

import "time"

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
