package models

import "time"

// Kategori laporan bug yang valid. Nilai ini dipakai bersama oleh validasi
// backend dan pilihan kategori di frontend.
const (
	BugReportCategoryUI             = "ui"
	BugReportCategoryAccount        = "account"
	BugReportCategoryLibrary        = "library"
	BugReportCategoryTransaction    = "transaction"
	BugReportCategoryRewardsVoucher = "rewards_voucher"
	BugReportCategoryGameDemo       = "game_demo"
	BugReportCategoryOther          = "other"
)

// Status tindak lanjut laporan bug yang valid.
const (
	BugReportStatusNew        = "new"
	BugReportStatusInProgress = "in_progress"
	BugReportStatusResolved   = "resolved"
	BugReportStatusRejected   = "rejected"
)

// BugReport menyimpan laporan bug yang dikirim pengguna terautentikasi.
// Status awal selalu "new" dan hanya dapat diubah melalui endpoint admin.
type BugReport struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null;index" json:"user_id"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	Category    string    `gorm:"size:30;not null;index" json:"category"`
	Description string    `gorm:"type:text;not null" json:"description"`
	Status      string    `gorm:"size:20;not null;default:'new';index" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Preload pelapor untuk kebutuhan admin. Password User tidak pernah
	// diserialisasi karena field Password memakai tag json:"-".
	User *User `gorm:"foreignKey:UserID;constraint:-" json:"user,omitempty"`
}
