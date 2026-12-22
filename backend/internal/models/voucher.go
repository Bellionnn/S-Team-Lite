package models

import "time"

// Voucher adalah kode diskon [GS] yang berlaku pada checkout game.
// Nilai diskon tidak pernah mengubah harga asli game; diskon diterapkan
// sebagai snapshot pada transaksi (voucher_code, discount_amount) dan
// dialokasikan per item di VoucherRedemption.
type Voucher struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	Code              string     `gorm:"size:50;uniqueIndex;not null" json:"code"`
	DiscountType      string     `gorm:"size:20;not null" json:"discount_type"` // nominal | percentage
	DiscountValue     uint64     `gorm:"not null;default:0" json:"discount_value"`
	MaxDiscountAmount uint64     `gorm:"not null;default:0" json:"max_discount_amount"` // 0 = tanpa batas
	MinimumSpend      uint64     `gorm:"not null;default:0" json:"minimum_spend"`
	UsageQuota        uint64     `gorm:"not null;default:0" json:"usage_quota"` // 0 = tanpa batas
	UsedCount         uint64     `gorm:"not null;default:0" json:"used_count"`
	PerUserLimit      uint64     `gorm:"not null;default:1" json:"per_user_limit"` // 0 = tanpa batas
	StartsAt          *time.Time `json:"starts_at,omitempty"`
	EndsAt            *time.Time `json:"ends_at,omitempty"`
	IsActive          bool       `gorm:"not null;default:true;index" json:"is_active"`
	AssignedUserID    *uint      `gorm:"index" json:"assigned_user_id,omitempty"`
	AssignedUser      *User      `gorm:"foreignKey:AssignedUserID" json:"assigned_user,omitempty"`
	Scope             string     `gorm:"size:20;not null;default:all" json:"scope"` // all | games | genres (categories legacy, tidak berlaku)
	Games             []Game     `gorm:"many2many:voucher_games;" json:"games,omitempty"`
	Genres            []Genre    `gorm:"many2many:voucher_genres;" json:"genres,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// VoucherRedemption mencatat penggunaan satu voucher pada satu transaksi.
// Siklus state: reserved (saat checkout) -> consumed (saat paid) atau
// released (gagal/batal/kedaluwarsa sebelum paid). Setelah consumed,
// refund tidak mengembalikan voucher menjadi tersedia.
type VoucherRedemption struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	VoucherID         uint      `gorm:"not null;index" json:"voucher_id"`
	Voucher           *Voucher  `gorm:"foreignKey:VoucherID" json:"voucher,omitempty"`
	UserID            uint      `gorm:"not null;index" json:"user_id"`
	User              *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	GameTransactionID uint      `gorm:"not null;uniqueIndex" json:"game_transaction_id"`
	CodeSnapshot      string    `gorm:"size:50;not null" json:"code_snapshot"`
	DiscountAmount    uint64    `gorm:"not null;default:0" json:"discount_amount"`
	State             string    `gorm:"size:20;not null;default:reserved;index" json:"state"`
	Allocation        string    `gorm:"type:text" json:"allocation,omitempty"` // JSON: [{item_id, discount_amount}]
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// GameCategory adalah relasi game ke kategori marketplace yang digunakan
// untuk scope voucher categories. Game dan Category dikelola terpisah;
// tabel gabungan ini dibuat melalui AutoMigrate yang sama seperti model
// voucher lain.
type GameCategory struct {
	GameID     uint `gorm:"primaryKey;not null" json:"game_id"`
	CategoryID uint `gorm:"primaryKey;not null" json:"category_id"`
}

func (GameCategory) TableName() string { return "game_categories" }
