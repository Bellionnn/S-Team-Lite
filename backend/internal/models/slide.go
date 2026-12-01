package models

import "time"

type Slide struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `gorm:"size:150;not null" json:"title"`
	ImageURL  string    `gorm:"type:text;not null" json:"image_url"`
	LinkURL   string    `gorm:"size:255" json:"link_url"`
	OrderNum  int       `gorm:"default:0" json:"order_num"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
