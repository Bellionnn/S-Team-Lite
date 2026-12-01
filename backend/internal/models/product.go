package models

import "time"

type Product struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	CategoryID    uint      `gorm:"not null;index" json:"category_id"`
	Category      *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Name          string    `gorm:"size:200;not null" json:"name"`
	Slug          string    `gorm:"size:220;index" json:"slug"`
	Description   string    `gorm:"type:text" json:"description"`
	Price         float64   `gorm:"not null" json:"price"`
	DiscountPrice float64   `gorm:"default:0" json:"discount_price"`
	Stock         int       `gorm:"default:0" json:"stock"`
	ImageURL      string    `gorm:"type:text;not null" json:"image_url"`
	SoldCount     int       `gorm:"default:0" json:"sold_count"`
	Rating        float64   `gorm:"default:5.0" json:"rating"`
	IsFlashSale   bool      `gorm:"default:false" json:"is_flash_sale"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
