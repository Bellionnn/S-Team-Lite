package models

import "time"

type GameWishlist struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_game_wishlist_user_game" json:"user_id"`
	GameID    uint      `gorm:"not null;uniqueIndex:idx_game_wishlist_user_game" json:"game_id"`
	CreatedAt time.Time `json:"created_at"`
}
