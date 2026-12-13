package models

import "time"

type GameCartItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_game_cart_user_game" json:"user_id"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	GameID    uint      `gorm:"not null;uniqueIndex:idx_game_cart_user_game" json:"game_id"`
	Game      *Game     `gorm:"foreignKey:GameID" json:"game,omitempty"`
	Quantity  int       `gorm:"not null;default:1" json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
