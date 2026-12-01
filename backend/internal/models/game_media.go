package models

import "time"

type GameMedia struct {
    ID            uint      `gorm:"primaryKey" json:"id"`
    GameID        uint      `gorm:"not null;index" json:"game_id"`
    MediaType     string    `gorm:"size:30;not null" json:"media_type"`
    URL           string    `gorm:"type:text;not null" json:"url"`
    ThumbnailURL  string    `gorm:"type:text" json:"thumbnail_url"`
    Caption       string    `gorm:"size:255" json:"caption"`
    SortOrder     int       `gorm:"not null;default:0" json:"sort_order"`
    IsPrimary     bool      `gorm:"not null;default:false" json:"is_primary"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}
