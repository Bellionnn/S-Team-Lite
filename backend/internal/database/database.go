package database

import (
	"log"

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
	); err != nil {
		log.Fatalf("Gagal melakukan migrasi marketplace lama: %v", err)
	}

	log.Println("Migrasi marketplace lama berhasil!")

	// Katalog game menggunakan migrasi SQL terpisah.
	// Lihat internal/database/migrations/001_create_game_catalog.sql.
	// Jangan menjalankan AutoMigrate untuk model game di sini.

	// Seeder marketplace lama tetap dipertahankan.
	SeedData(db)

	// Seeder katalog game digital.
	if err := SeedGameCatalog(db); err != nil {
		log.Fatalf("Gagal melakukan seeder katalog game: %v", err)
	}

	log.Println("Seeder katalog game berhasil!")

	DB = db
	return db
}
