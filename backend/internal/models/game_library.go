package models

import "time"

type GameLibrary struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_game" json:"user_id"`
	GameID    uint      `gorm:"not null;uniqueIndex:idx_user_game" json:"game_id"`
	Game      *Game     `gorm:"foreignKey:GameID" json:"game,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
