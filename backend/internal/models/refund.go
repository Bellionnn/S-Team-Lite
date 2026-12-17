package models

import "time"

// RefundRequest adalah pengajuan refund per item game dalam satu transaksi.
// Status pengajuan refund dipisahkan dari status pembayaran transaksi:
// submitted -> under_review -> approved/rejected -> processing -> completed.
// Transaksi hanya berubah menjadi refunded setelah pengembalian dana
// benar-benar selesai (completed), bukan saat pengajuan disetujui.
type RefundRequest struct {
	ID                    uint             `gorm:"primaryKey" json:"id"`
	UserID                uint             `gorm:"not null;index" json:"user_id"`
	User                  *User            `gorm:"foreignKey:UserID" json:"user,omitempty"`
	GameTransactionID     uint             `gorm:"not null;index" json:"game_transaction_id"`
	Transaction           *GameTransaction `gorm:"foreignKey:GameTransactionID" json:"transaction,omitempty"`
	GameTransactionItemID uint             `gorm:"not null;index" json:"game_transaction_item_id"`
	GameID                uint             `gorm:"not null;index" json:"game_id"`
	GameName              string           `gorm:"size:200;not null" json:"game_name"`
	InvoiceNumber         string           `gorm:"size:50;not null;index" json:"invoice_number"`
	Status                string           `gorm:"size:20;not null;default:submitted;index" json:"status"`
	Eligibility           string           `gorm:"size:20;not null;index" json:"eligibility"`
	EligibilityNotes      string           `gorm:"type:text" json:"eligibility_notes"`
	ReasonCode            string           `gorm:"size:50" json:"reason_code"`
	ReasonText            string           `gorm:"type:text" json:"reason_text"`
	RefundAmount          uint64           `gorm:"not null;default:0" json:"refund_amount"`
	PaymentMethod         string           `gorm:"size:50" json:"payment_method"`
	RefundMethod          string           `gorm:"size:50" json:"refund_method"`
	ExternalReference     string           `gorm:"size:255" json:"external_reference"`
	PlaytimeMinutes       *int             `json:"playtime_minutes"`
	DecidedBy             *uint            `json:"decided_by,omitempty"`
	DecisionReason        string           `gorm:"type:text" json:"decision_reason"`
	DecidedAt             *time.Time       `json:"decided_at,omitempty"`
	ProcessedAt           *time.Time       `json:"processed_at,omitempty"`
	CompletedAt           *time.Time       `json:"completed_at,omitempty"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}

// GameTransactionStatusHistory mencatat setiap perubahan status transaksi
// resmi (pending, paid, cancelled, failed, refunded, expired).
type GameTransactionStatusHistory struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	GameTransactionID uint      `gorm:"not null;index" json:"game_transaction_id"`
	FromStatus        string    `gorm:"size:20" json:"from_status"`
	ToStatus          string    `gorm:"size:20;not null;index" json:"to_status"`
	Source            string    `gorm:"size:50;not null" json:"source"`
	Note              string    `gorm:"type:text" json:"note"`
	ActorUserID       uint      `gorm:"not null;default:0;index" json:"actor_user_id"`
	CreatedAt         time.Time `json:"created_at"`
}
