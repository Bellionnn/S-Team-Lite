package models

import "time"

type GameTransaction struct {
    ID              uint                  `gorm:"primaryKey" json:"id"`
    InvoiceNumber   string                `gorm:"size:50;uniqueIndex;not null" json:"invoice_number"`
    UserID          uint                  `gorm:"not null;index" json:"user_id"`
    User            *User                 `gorm:"foreignKey:UserID" json:"user,omitempty"`
    PaymentMethod   string                `gorm:"size:50;not null" json:"payment_method"`
    TotalAmount     uint64                `gorm:"not null;default:0" json:"total_amount"`
    Status          string                `gorm:"size:30;not null;default:pending;index" json:"status"`
    Notes           string                `gorm:"type:text" json:"notes"`
    PaymentDeadline time.Time             `json:"payment_deadline"`
    PaymentProof    string                `gorm:"size:255" json:"payment_proof"`
    Items           []GameTransactionItem `gorm:"foreignKey:GameTransactionID" json:"items"`
    CreatedAt       time.Time             `json:"created_at"`
    UpdatedAt       time.Time             `json:"updated_at"`
}

type GameTransactionItem struct {
    ID                uint      `gorm:"primaryKey" json:"id"`
    GameTransactionID uint      `gorm:"not null;index" json:"game_transaction_id"`
    Game              *Game     `gorm:"foreignKey:GameID" json:"game,omitempty"`
    GameID            uint      `gorm:"not null;index" json:"game_id"`
    GameName          string    `gorm:"size:200;not null" json:"game_name"`
    GamePrice         uint64    `gorm:"not null" json:"game_price"`
    Quantity          int       `gorm:"not null" json:"quantity"`
    Subtotal          uint64    `gorm:"not null" json:"subtotal"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}