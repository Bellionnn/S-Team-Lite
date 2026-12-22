package database

import (
	"log"
	"os"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB(cfg *config.Config) *gorm.DB {
	dsn := cfg.GetDSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database MySQL: %v", err)
	}

	log.Println("Berhasil terhubung ke database MySQL!")

	// Migrasi marketplace lama.
	// Tabel dan data marketplace lama tetap dipertahankan.
	// AutoMigrate hanya dijalankan secara eksplisit (AUTO_MIGRATE=true).
	// Startup normal tidak boleh mengubah skema database utama tanpa
	// persetujuan. Migrasi Stage I/J yang tertunda lihat laporan Stage J-A.
	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := db.AutoMigrate(
			&models.User{},
			&models.Slide{},
			&models.Category{},
			&models.Product{},
			&models.CartItem{},
			&models.Transaction{},
			&models.TransactionItem{},
			&models.GameWishlist{},
			&models.GameCartItem{},
			&models.GameTransaction{},
			&models.GameTransactionItem{},
			&models.GameLibrary{},
			&models.RefundRequest{},
			&models.GameTransactionStatusHistory{},
			&models.Voucher{},
			&models.VoucherRedemption{},
			&models.VoucherClaim{},
			&models.BugReport{},
			&models.GameCategory{},
			&models.Genre{},
			&models.RewardPointAccount{},
			&models.RewardPointLedger{},
			&models.RewardItem{},
			&models.RewardRedemption{},
			&models.BadgeOwnership{},
			&models.GameEvent{},
			&models.GameEventGame{},
			&models.SeasonalSale{},
			&models.SeasonalSaleGame{},
		); err != nil {
			log.Fatalf("Gagal melakukan migrasi marketplace lama: %v", err)
		}
		log.Println("Migrasi marketplace lama berhasil!")
	} else {
		log.Println("AutoMigrate dilewati (AUTO_MIGRATE != true). Skema database tidak diubah saat startup.")
	}

	// Katalog game menggunakan migrasi SQL terpisah.
	// Lihat internal/database/migrations/001_create_game_catalog.sql.
	// Jangan menjalankan AutoMigrate untuk model game di sini.

	// Seeder hanya dijalankan secara eksplisit (RUN_SEEDERS=true).
	// Startup normal tidak boleh menambahkan data demo atau mengubah
	// katalog yang sudah ada. Fungsi SeedData dan SeedGameCatalog
	// tetap tersedia dan tidak dihapus.
	if os.Getenv("RUN_SEEDERS") == "true" {
		SeedData(db)

		if err := SeedGameCatalog(db); err != nil {
			log.Fatalf("Gagal melakukan seeder katalog game: %v", err)
		}
		log.Println("Seeder katalog game berhasil!")
	} else {
		log.Println("Seeder dilewati (RUN_SEEDERS != true). Tidak ada data demo yang ditambahkan saat startup.")
	}

	DB = db
	return db
}
