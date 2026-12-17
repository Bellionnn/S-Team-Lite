package models

import "time"

// RewardPointAccount menyimpan saldo poin pengguna.
// Satu akun per pengguna (unik pada UserID).
type RewardPointAccount struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserID           uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	Balance          uint64    `gorm:"not null;default:0" json:"balance"`
	LifetimeEarned   uint64    `gorm:"not null;default:0" json:"lifetime_earned"`
	LifetimeRedeemed uint64    `gorm:"not null;default:0" json:"lifetime_redeemed"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	User *User `gorm:"foreignKey:UserID;constraint:-" json:"user,omitempty"`
}

// RewardPointLedger mencatat setiap perubahan poin secara immutable.
// Jangan mengedit atau menghapus catatan ledger yang sudah tercatat.
type RewardPointLedger struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"not null;index" json:"user_id"`
	Amount        int64     `gorm:"not null" json:"amount"` // positif untuk kredit, negatif untuk debit
	Type          string    `gorm:"size:30;not null;index" json:"type"`
	ReferenceType string    `gorm:"size:30" json:"reference_type"`
	ReferenceID   uint      `gorm:"index" json:"reference_id"`
	Description   string    `gorm:"type:text" json:"description"`
	BalanceAfter  uint64    `gorm:"not null" json:"balance_after"`
	CreatedAt     time.Time `json:"created_at"`
}

// Tipe ledger standar
const (
	LedgerTypeEarnPurchase    = "earn_purchase"
	LedgerTypeRedeemDebit     = "redeem_debit"
	LedgerTypeRefundClawback  = "refund_clawback"
	LedgerTypeAdminAdjustment = "admin_adjustment"
)

// RewardItem adalah item di katalog reward yang dapat ditukar dengan poin.
type RewardItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	ImageURL    string    `gorm:"size:500" json:"image_url"`
	RewardType  string    `gorm:"size:20;not null" json:"reward_type"` // voucher | badge
	PointsCost  uint64    `gorm:"not null;default:0" json:"points_cost"`
	Stock       int       `gorm:"not null;default:0" json:"stock"` // 0 = unlimited
	IsActive    bool      `gorm:"not null;default:true;index" json:"is_active"`
	Metadata    string    `gorm:"type:text" json:"metadata,omitempty"` // JSON untuk data tambahan (mis. voucher config)
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Tipe reward standar
const (
	RewardTypeVoucher = "voucher"
	RewardTypeBadge   = "badge"
)

// RewardRedemption mencatat penukaran reward oleh pengguna.
type RewardRedemption struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"not null;index" json:"user_id"`
	RewardItemID    uint      `gorm:"not null;index" json:"reward_item_id"`
	PointsSpent     uint64    `gorm:"not null" json:"points_spent"`
	Status          string    `gorm:"size:20;not null;default:completed;index" json:"status"` // completed | failed
	IdempotencyKey  string    `gorm:"size:100;uniqueIndex" json:"idempotency_key"`
	IssuedVoucherID *uint     `gorm:"index" json:"issued_voucher_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	RewardItem    *RewardItem `gorm:"foreignKey:RewardItemID;constraint:-" json:"reward,omitempty"`
	User          *User       `gorm:"foreignKey:UserID;constraint:-" json:"user,omitempty"`
	IssuedVoucher *Voucher    `gorm:"foreignKey:IssuedVoucherID;constraint:-" json:"issued_voucher,omitempty"`
}

// BadgeOwnership mencatat kepemilikan badge oleh pengguna.
// Mencegah kepemilikan duplikat badge yang sama.
type BadgeOwnership struct {
	UserID       uint      `gorm:"primaryKey;not null" json:"user_id"`
	RewardItemID uint      `gorm:"primaryKey;not null" json:"reward_item_id"`
	CreatedAt    time.Time `json:"created_at"`
}
