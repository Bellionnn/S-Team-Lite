package models

import "time"

// Sumber kepemilikan voucher untuk derivasi My Vouchers.
const (
	VoucherSourceReward     = "reward"
	VoucherSourceRedeemCode = "redeem_code"
	VoucherSourceAssigned   = "assigned"
)

// VoucherClaim mencatat kepemilikan voucher yang diklaim pengguna melalui
// kode redeem. Satu pengguna hanya dapat mengklaim voucher yang sama satu
// kali (unique index user_id + voucher_id). Klaim tidak mengubah used_count;
// kuota tetap dikonsumsi oleh mekanisme reservasi checkout yang sudah ada.
type VoucherClaim struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_voucher_claims_user_voucher" json:"user_id"`
	VoucherID uint      `gorm:"not null;uniqueIndex:idx_voucher_claims_user_voucher;index" json:"voucher_id"`
	Source    string    `gorm:"size:30;not null;default:'redeem_code'" json:"source"`
	ClaimedAt time.Time `gorm:"not null" json:"claimed_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    *User    `gorm:"foreignKey:UserID;constraint:-" json:"user,omitempty"`
	Voucher *Voucher `gorm:"foreignKey:VoucherID;constraint:-" json:"voucher,omitempty"`
}

func (VoucherClaim) TableName() string { return "voucher_claims" }
