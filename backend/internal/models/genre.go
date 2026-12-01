package models

import "time"

type Genre struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    Name        string    `gorm:"size:100;not null" json:"name"`
    Slug        string    `gorm:"size:120;uniqueIndex;not null" json:"slug"`
    Description string    `gorm:"type:text" json:"description"`
    Games       []Game    `gorm:"many2many:game_genres;" json:"games,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
