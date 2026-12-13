package database

import (
	"log"
	"os"

	"ecommerce-backend/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) {
	// 1. Seed Users (Admin & Customer)
	var userCount int64
        db.Model(&models.User{}).Count(&userCount)
        if userCount == 0 {
                adminPassword := os.Getenv("ADMIN_SEED_PASSWORD")
                userPassword := os.Getenv("USER_SEED_PASSWORD")

                if adminPassword == "" || userPassword == "" {
                        log.Println("Seeder: Akun awal dilewati. Password seed belum dikonfigurasi.")
                } else {
                        adminHash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
                        if err != nil {
                                log.Printf("Seeder: Gagal membuat hash password Admin: %v", err)
                        } else {
                                userHash, err := bcrypt.GenerateFromPassword([]byte(userPassword), bcrypt.DefaultCost)
                                if err != nil {
                                        log.Printf("Seeder: Gagal membuat hash password User: %v", err)
                                } else {
                                        users := []models.User{
                                                {
                                                        Name:     "Admin [GS] Game Store",
                                                        Email:    "admin@gs-gamestore.test",
                                                        Password: string(adminHash),
                                                        Phone:    "081234567890",
                                                        Address:  "Central Tech Hub, Manhattan, New York",
                                                        Role:     "admin",
                                                },
                                                {
                                                        Name:     "[GS] Game Store Member",
                                                        Email:    "user@gs-gamestore.test",
                                                        Password: string(userHash),
                                                        Phone:    "089876543210",
                                                        Address:  "Maple Street No. 42, Brooklyn, New York",
                                                        Role:     "user",
                                                },
                                        }

                                        if err := db.Create(&users).Error; err != nil {
                                                log.Printf("Seeder: Gagal membuat akun awal: %v", err)
                                        } else {
                                                log.Println("Seeder: Berhasil menambahkan akun awal [GS] Game Store!")
                                        }
                                }
                        }
                }
        }

        // 2. Seed Slides
	var slideCount int64
	db.Model(&models.Slide{}).Count(&slideCount)
	if slideCount == 0 {
		slides := []models.Slide{
			{
				Title:    "Sale 30% Off Future Football Boots & Sport Gear",
				ImageURL: "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=1200&auto=format&fit=crop&q=80",
				LinkURL:  "/products",
				OrderNum: 1,
				IsActive: true,
			},
			{
				Title:    "Next Generation 4K Pro Audio & Studio Headphones",
				ImageURL: "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=1200&auto=format&fit=crop&q=80",
				LinkURL:  "/products",
				OrderNum: 2,
				IsActive: true,
			},
			{
				Title:    "Smartwatches With AMOLED Display & Fitness Sensor",
				ImageURL: "https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=1200&auto=format&fit=crop&q=80",
				LinkURL:  "/products",
				OrderNum: 3,
				IsActive: true,
			},
		}
		db.Create(&slides)
		log.Println("Seeder: Berhasil menambahkan banner slide [GS] Game Store!")
	}

	// 3. Seed Categories
	var categoryCount int64
	db.Model(&models.Category{}).Count(&categoryCount)
	if categoryCount == 0 {
		categories := []models.Category{
			{
				Name:        "Elektronik",
				Slug:        "elektronik",
				IconURL:     "https://images.unsplash.com/photo-1498049794561-7780e7231661?w=200&auto=format&fit=crop&q=80",
				Description: "Berbagai perlengkapan elektronik rumah dan gadget terkini",
			},
			{
				Name:        "Fashion Pria",
				Slug:        "fashion-pria",
				IconURL:     "https://images.unsplash.com/photo-1617137984095-74e4e5e3613f?w=200&auto=format&fit=crop&q=80",
				Description: "Pakaian, sepatu, dan aksesoris pria trendi",
			},
			{
				Name:        "Fashion Wanita",
				Slug:        "fashion-wanita",
				IconURL:     "https://images.unsplash.com/photo-1483985988355-763728e1935b?w=200&auto=format&fit=crop&q=80",
				Description: "Koleksi busana wanita terkini dengan gaya elegan",
			},
			{
				Name:        "Handphone & Aksesoris",
				Slug:        "handphone-aksesoris",
				IconURL:     "https://images.unsplash.com/photo-1511707171634-5f897ff02aa9?w=200&auto=format&fit=crop&q=80",
				Description: "Smartphone, case pelindung, kabel charger, dan TWS",
			},
			{
				Name:        "Komputer & Laptop",
				Slug:        "komputer-laptop",
				IconURL:     "https://images.unsplash.com/photo-1496181133206-80ce9b88a853?w=200&auto=format&fit=crop&q=80",
				Description: "Laptop kuliah, keyboard mekanikal, dan aksesoris PC",
			},
			{
				Name:        "Kecantikan & Perawatan",
				Slug:        "kecantikan",
				IconURL:     "https://images.unsplash.com/photo-1522335789203-aabd1fc54bc9?w=200&auto=format&fit=crop&q=80",
				Description: "Skincare, kosmetik, dan perawatan tubuh terpercaya",
			},
			{
				Name:        "Makanan & Minuman",
				Slug:        "makanan-minuman",
				IconURL:     "https://images.unsplash.com/photo-1509440159596-0249088772ff?w=200&auto=format&fit=crop&q=80",
				Description: "Camilan, kopi instan, dan minuman segar siap seduh",
			},
			{
				Name:        "Hobi & Olahraga",
				Slug:        "hobi-olahraga",
				IconURL:     "https://images.unsplash.com/photo-1461896836934-ffe607ba8211?w=200&auto=format&fit=crop&q=80",
				Description: "Alat olahraga, perlengkapan outdoor, dan pernak-pernik hobi",
			},
		}
		db.Create(&categories)
		log.Println("Seeder: Berhasil menambahkan kategori produk!")
	}

	// 4. Seed Products
	var productCount int64
	db.Model(&models.Product{}).Count(&productCount)
	if productCount == 0 {
		var cat1, cat2, cat4, cat5, cat6, cat7 models.Category
		db.Where("slug = ?", "elektronik").First(&cat1)
		db.Where("slug = ?", "fashion-pria").First(&cat2)
		db.Where("slug = ?", "handphone-aksesoris").First(&cat4)
		db.Where("slug = ?", "komputer-laptop").First(&cat5)
		db.Where("slug = ?", "kecantikan").First(&cat6)
		db.Where("slug = ?", "makanan-minuman").First(&cat7)

		products := []models.Product{
			{
				CategoryID:    cat4.ID,
				Name:          "Earphone Bluetooth TWS Wireless Bass Stereo HiFi Noise Reduction",
				Slug:          "tws-wireless-earphone-bluetooth-stereo",
				Description:   "Earphone Bluetooth True Wireless Stereo (TWS) dengan suara bass bertenaga, latency rendah cocok untuk gaming dan mendengarkan musik, baterai tahan hingga 24 jam dengan case pengisi daya.",
				Price:         199000,
				DiscountPrice: 79000,
				Stock:         120,
				ImageURL:      "https://images.unsplash.com/photo-1590658268037-6bf12165a8df?w=600&auto=format&fit=crop&q=80",
				SoldCount:     1420,
				Rating:        4.9,
				IsFlashSale:   true,
			},
			{
				CategoryID:    cat5.ID,
				Name:          "Keyboard Mekanikal Gaming RGB 60% Blue Switch Portable",
				Slug:          "keyboard-mekanikal-gaming-rgb-60-blue-switch",
				Description:   "Keyboard mekanikal 61 tombol dengan efek lampu RGB dinamis, responsive blue switch dengan sensasi tactile yang mantap untuk mengetik tugas kuliah dan bermain game.",
				Price:         350000,
				DiscountPrice: 235000,
				Stock:         45,
				ImageURL:      "https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=600&auto=format&fit=crop&q=80",
				SoldCount:     856,
				Rating:        4.8,
				IsFlashSale:   true,
			},
			{
				CategoryID:    cat4.ID,
				Name:          "Powerbank 20000mAh Fast Charging 22.5W Dual Output LED Indicator",
				Slug:          "powerbank-20000mah-fast-charging-dual-output",
				Description:   "Powerbank kapasitas besar 20.000 mAh dengan teknologi pengisian cepat QC 3.0 & PD 20W. Aman dibawa ke dalam kabin pesawat, proteksi ganda terhadap korsleting.",
				Price:         275000,
				DiscountPrice: 145000,
				Stock:         80,
				ImageURL:      "https://images.unsplash.com/photo-1609091839311-d5365f9ff1c5?w=600&auto=format&fit=crop&q=80",
				SoldCount:     3200,
				Rating:        4.9,
				IsFlashSale:   true,
			},
			{
				CategoryID:    cat5.ID,
				Name:          "Mouse Wireless Silent Click Ergonomis 2.4GHz + Bluetooth Rechargeable",
				Slug:          "mouse-wireless-silent-click-ergonomis",
				Description:   "Mouse wireless tanpa suara klik (silent click), nyaman di genggaman tangan, baterai bisa diisi ulang tanpa perlu ganti baterai, jangkauan nirkabel hingga 10 meter.",
				Price:         120000,
				DiscountPrice: 65000,
				Stock:         200,
				ImageURL:      "https://images.unsplash.com/photo-1615663245857-ac93bb7c39e7?w=600&auto=format&fit=crop&q=80",
				SoldCount:     4510,
				Rating:        4.8,
				IsFlashSale:   true,
			},
			{
				CategoryID:    cat2.ID,
				Name:          "Kaos Polos Pria Katun Combed 30s Premium Lengan Pendek Lembut",
				Slug:          "kaos-polos-pria-katun-combed-30s-premium",
				Description:   "T-shirt polos berbahan 100% Cotton Combed 30s kualitas ekspor. Bahan adem, menyerap keringat dengan baik, jahitan rantai rapi, sangat nyaman untuk kuliah santai.",
				Price:         65000,
				DiscountPrice: 38000,
				Stock:         350,
				ImageURL:      "https://images.unsplash.com/photo-1521572267360-ee0c2909d518?w=600&auto=format&fit=crop&q=80",
				SoldCount:     12500,
				Rating:        4.9,
				IsFlashSale:   false,
			},
			{
				CategoryID:    cat2.ID,
				Name:          "Jaket Hoodie Pria Oversize Fleece Tebal Hangat Streetwear Minimalis",
				Slug:          "jaket-hoodie-pria-oversize-fleece-streetwear",
				Description:   "Sweater hoodie model oversized dengan material cotton fleece gramasi tebal namun tetap lembut di kulit. Kantong kanguru di bagian depan, tali serut yang kuat.",
				Price:         220000,
				DiscountPrice: 135000,
				Stock:         65,
				ImageURL:      "https://images.unsplash.com/photo-1556905055-8f358a7a47b2?w=600&auto=format&fit=crop&q=80",
				SoldCount:     2100,
				Rating:        4.8,
				IsFlashSale:   false,
			},
			{
				CategoryID:    cat1.ID,
				Name:          "Smart Watch Waterproof IP68 Monitor Detak Jantung Olahraga Fitness Tracker",
				Slug:          "smart-watch-waterproof-ip68-fitness-tracker",
				Description:   "Jam tangan pintar multifungsi dengan layar sentuh HD, pelacak denyut jantung 24 jam, pengukur kalori olahraga, notifikasi pesan WhatsApp dan telepon masuk.",
				Price:         380000,
				DiscountPrice: 189000,
				Stock:         50,
				ImageURL:      "https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=600&auto=format&fit=crop&q=80",
				SoldCount:     980,
				Rating:        4.7,
				IsFlashSale:   false,
			},
			{
				CategoryID:    cat5.ID,
				Name:          "Tas Ransel Laptop Pria Wanita Anti Air USB Charging Port Kuliah & Kerja",
				Slug:          "tas-ransel-laptop-anti-air-usb-charging-port",
				Description:   "Backpack modern dengan kompartemen khusus laptop hingga ukuran 15.6 inch. Material tahan air (water repellent) dan dilengkapi lubang port kabel pengisi daya USB eksternal.",
				Price:         250000,
				DiscountPrice: 129000,
				Stock:         95,
				ImageURL:      "https://images.unsplash.com/photo-1553062407-98eeb64c6a62?w=600&auto=format&fit=crop&q=80",
				SoldCount:     3400,
				Rating:        4.9,
				IsFlashSale:   false,
			},
			{
				CategoryID:    cat6.ID,
				Name:          "Serum Wajah Niacinamide 10% Mencerahkan Bekas Jerawat & Melembabkan Kulit",
				Slug:          "serum-wajah-niacinamide-10-mencerahkan-kulit",
				Description:   "Serum pencerah wajah dengan kandungan Niacinamide 10% dan Hyaluronic Acid. Membantu memudarkan noda hitam, meratakan warna kulit, serta mengontrol sebum berlebih.",
				Price:         110000,
				DiscountPrice: 75000,
				Stock:         150,
				ImageURL:      "https://images.unsplash.com/photo-1620916566398-39f1143ab7be?w=600&auto=format&fit=crop&q=80",
				SoldCount:     5700,
				Rating:        5.0,
				IsFlashSale:   false,
			},
			{
				CategoryID:    cat7.ID,
				Name:          "Kopi Arabika Gayo Aceh Single Origin Roasted Beans 250gr Wangi & Nikmat",
				Slug:          "kopi-arabika-gayo-aceh-single-origin-250gr",
				Description:   "Biji kopi arabika pilihan dari dataran tinggi Gayo, dipanggang dengan profil medium roast. Menghasilkan aroma fruity yang harum, keasaman seimbang, dan aftertaste manis.",
				Price:         95000,
				DiscountPrice: 68000,
				Stock:         75,
				ImageURL:      "https://images.unsplash.com/photo-1559056199-641a0ac8b55e?w=600&auto=format&fit=crop&q=80",
				SoldCount:     1820,
				Rating:        4.9,
				IsFlashSale:   false,
			},
			{
				CategoryID:    cat1.ID,
				Name:          "Lampu Meja Belajar LED Eye-Care Lipat Dimmer 3 Mode Warna USB Rechargeable",
				Slug:          "lampu-meja-belajar-led-eye-care-lipat-dimmer",
				Description:   "Lampu belajar pelindung mata bebas radiasi cahaya biru, 3 mode temperatur warna (warm white, natural, cool daylight) dengan baterai tanam tahan lama untuk belajar malam.",
				Price:         130000,
				DiscountPrice: 62000,
				Stock:         110,
				ImageURL:      "https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80",
				SoldCount:     2450,
				Rating:        4.8,
				IsFlashSale:   true,
			},
			{
				CategoryID:    cat4.ID,
				Name:          "Stand Holder HP Meja Bahan Aluminium Kokoh Bisa Diatur Ketinggian & Sudut",
				Slug:          "stand-holder-hp-meja-aluminium-kokoh",
				Description:   "Dudukan smartphone dan tablet bahan alloy metal premium dengan bantalan karet anti-slip. Sudut kemiringan dan tinggi dapat disesuaikan untuk zoom meeting atau nonton video.",
				Price:         75000,
				DiscountPrice: 35000,
				Stock:         230,
				ImageURL:      "https://images.unsplash.com/photo-1586105251261-72a756497a11?w=600&auto=format&fit=crop&q=80",
				SoldCount:     6100,
				Rating:        4.9,
				IsFlashSale:   false,
			},
		}
		db.Create(&products)
		log.Println("Seeder: Berhasil menambahkan produk-produk Shopee!")
	}
}
