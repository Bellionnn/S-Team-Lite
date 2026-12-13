package database

import (
	"fmt"

	"ecommerce-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type gameSeed struct {
	Name        string
	Slug        string
	Description string
	Developer   string
	Publisher   string
	Price       uint64
	Platforms   []string
	Featured    bool
	Genres      []string
	Tags        []string
}

func SeedGameCatalog(db *gorm.DB) error {
	genres := []models.Genre{
		{Name: "Action", Slug: "action", Description: "Game dengan fokus aksi dan pertarungan."},
		{Name: "Adventure", Slug: "adventure", Description: "Game eksplorasi dan petualangan."},
		{Name: "RPG", Slug: "rpg", Description: "Role-playing game dengan perkembangan karakter."},
		{Name: "Strategy", Slug: "strategy", Description: "Game strategi dan perencanaan."},
		{Name: "Simulation", Slug: "simulation", Description: "Game simulasi aktivitas dan kehidupan."},
		{Name: "Racing", Slug: "racing", Description: "Game balapan kendaraan."},
		{Name: "Sports", Slug: "sports", Description: "Game olahraga."},
		{Name: "Horror", Slug: "horror", Description: "Game bertema horor dan ketegangan."},
		{Name: "Puzzle", Slug: "puzzle", Description: "Game teka-teki dan pemecahan masalah."},
		{Name: "Platformer", Slug: "platformer", Description: "Game platform dan tantangan level."},
		{Name: "Casual", Slug: "casual", Description: "Game santai dan mudah dimainkan."},
		{Name: "Indie", Slug: "indie", Description: "Game dari pengembang independen."},
	}

	tags := []models.Tag{
		{Name: "Singleplayer", Slug: "singleplayer"},
		{Name: "Multiplayer", Slug: "multiplayer"},
		{Name: "Online Co-op", Slug: "online-co-op"},
		{Name: "Local Co-op", Slug: "local-co-op"},
		{Name: "Open World", Slug: "open-world"},
		{Name: "Story Rich", Slug: "story-rich"},
		{Name: "First-Person", Slug: "first-person"},
		{Name: "Third-Person", Slug: "third-person"},
		{Name: "Controller Support", Slug: "controller-support"},
		{Name: "PvP", Slug: "pvp"},
		{Name: "PvE", Slug: "pve"},
		{Name: "Survival", Slug: "survival"},
		{Name: "Sandbox", Slug: "sandbox"},
		{Name: "Roguelike", Slug: "roguelike"},
		{Name: "Early Access", Slug: "early-access"},
	}

	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		DoNothing: true,
	}).Create(&genres).Error; err != nil {
		return err
	}

	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		DoNothing: true,
	}).Create(&tags).Error; err != nil {
		return err
	}

	games := []gameSeed{
		{
			Name: "Stardew Valley", Slug: "stardew-valley",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Bangun kehidupan baru di sebuah desa, bertani, menjelajah, dan menjalin hubungan dengan penduduk sekitar.",
			Developer:   "ConcernedApe", Publisher: "ConcernedApe", Price: 75000,
			Featured: true,
			Genres:   []string{"simulation", "rpg", "casual", "indie"},
			Tags:     []string{"singleplayer", "multiplayer", "sandbox"},
		},
		{
			Name: "Hollow Knight", Slug: "hollow-knight",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Jelajahi kerajaan bawah tanah yang luas dalam petualangan action-platformer bergaya metroidvania.",
			Developer:   "Team Cherry", Publisher: "Team Cherry", Price: 85000,
			Featured: true,
			Genres:   []string{"action", "adventure", "platformer", "indie"},
			Tags:     []string{"singleplayer", "controller-support"},
		},
		{
			Name: "Hades", Slug: "hades",
			Platforms:   []string{"windows", "mac"},
			Description: "Hadapi tantangan dunia bawah dalam game action roguelike dengan cerita dan karakter yang kuat.",
			Developer:   "Supergiant Games", Publisher: "Supergiant Games", Price: 125000,
			Featured: true,
			Genres:   []string{"action", "rpg", "indie"},
			Tags:     []string{"singleplayer", "roguelike", "controller-support"},
		},
		{
			Name: "Terraria", Slug: "terraria",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Gali, bangun, jelajahi, dan bertahan hidup di dunia sandbox yang penuh kemungkinan.",
			Developer:   "Re-Logic", Publisher: "Re-Logic", Price: 65000,
			Genres: []string{"adventure", "action", "indie"},
			Tags:   []string{"singleplayer", "multiplayer", "sandbox", "survival"},
		},
		{
			Name: "Euro Truck Simulator 2", Slug: "euro-truck-simulator-2",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Jelajahi berbagai kota dan jalan raya Eropa sebagai pengemudi truk dalam simulasi berkendara.",
			Developer:   "SCS Software", Publisher: "SCS Software", Price: 95000,
			Genres: []string{"simulation", "indie"},
			Tags:   []string{"singleplayer", "multiplayer", "controller-support"},
		},
		{
			Name: "Portal 2", Slug: "portal-2",
			Platforms:   []string{"windows", "linux"},
			Description: "Pecahkan berbagai teka-teki menggunakan portal dalam petualangan puzzle berbasis fisika.",
			Developer:   "Valve", Publisher: "Valve", Price: 55000,
			Genres: []string{"puzzle", "adventure"},
			Tags:   []string{"singleplayer", "multiplayer", "online-co-op"},
		},
		{
			Name: "The Witcher 3: Wild Hunt", Slug: "the-witcher-3",
			Platforms:   []string{"windows"},
			Description: "Ikuti perjalanan seorang pemburu monster profesional dalam dunia fantasi yang luas.",
			Developer:   "CD PROJEKT RED", Publisher: "CD PROJEKT RED", Price: 150000,
			Featured: true,
			Genres:   []string{"rpg", "adventure"},
			Tags:     []string{"singleplayer", "open-world", "story-rich", "third-person"},
		},
		{
			Name: "Left 4 Dead 2", Slug: "left-4-dead-2",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Bekerja sama dengan pemain lain untuk melewati berbagai skenario survival co-op.",
			Developer:   "Valve", Publisher: "Valve", Price: 45000,
			Genres: []string{"action", "horror"},
			Tags:   []string{"multiplayer", "online-co-op", "first-person", "pve"},
		},
		{
			Name: "Celeste", Slug: "celeste",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Bantu Madeline melewati perjalanan platforming yang menantang di sebuah gunung.",
			Developer:   "Maddy Makes Games", Publisher: "Maddy Makes Games", Price: 70000,
			Genres: []string{"platformer", "indie"},
			Tags:   []string{"singleplayer", "controller-support"},
		},
		{
			Name: "Dead Cells", Slug: "dead-cells",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Jelajahi area yang terus berubah dalam perpaduan action-platformer dan roguelike.",
			Developer:   "Motion Twin", Publisher: "Motion Twin", Price: 95000,
			Genres: []string{"action", "platformer", "indie"},
			Tags:   []string{"singleplayer", "roguelike", "controller-support"},
		},
		{
			Name: "Slime Rancher", Slug: "slime-rancher",
			Platforms:   []string{"windows", "mac", "linux"},
			Description: "Kelola peternakan slime, kumpulkan sumber daya, dan jelajahi dunia yang penuh warna.",
			Developer:   "Monomi Park", Publisher: "Monomi Park", Price: 85000,
			Genres: []string{"simulation", "adventure", "casual", "indie"},
			Tags:   []string{"singleplayer", "sandbox", "open-world"},
		},
		{
			Name: "Ori and the Blind Forest", Slug: "ori-and-the-blind-forest",
			Platforms:   []string{"windows"},
			Description: "Ikuti petualangan platforming dengan eksplorasi dan kisah emosional di sebuah hutan ajaib.",
			Developer:   "Moon Studios", Publisher: "Xbox Game Studios", Price: 90000,
			Genres: []string{"adventure", "platformer", "indie"},
			Tags:   []string{"singleplayer", "story-rich", "controller-support"},
		},
	}

	for _, item := range games {
		imagePath := "/images/games/" + item.Slug + "/header.jpg"

		var game models.Game
		err := db.Where("slug = ?", item.Slug).First(&game).Error

		if err == gorm.ErrRecordNotFound {
			game = models.Game{
				Name:             item.Name,
				Slug:             item.Slug,
				ShortDescription: item.Description,
				Description:      item.Description,
				Developer:        item.Developer,
				Publisher:        item.Publisher,
				Price:            item.Price,
				Currency:         "IDR",
				IsFree:           false,
				Status:           "published",
				IsFeatured:       item.Featured,
				CoverImageURL:    imagePath,
				HeaderImageURL:   imagePath,
			}

			if err := db.Create(&game).Error; err != nil {
				return fmt.Errorf("gagal membuat game %s: %w", item.Slug, err)
			}
		} else if err != nil {
			return fmt.Errorf("gagal mencari game %s: %w", item.Slug, err)
		}

		// Perbarui hanya daftar platform, tanpa menimpa data game lainnya.
		if err := db.Model(&game).
			Select("Platforms").
			Updates(models.Game{Platforms: item.Platforms}).Error; err != nil {
			return fmt.Errorf("gagal memperbarui platform game %s: %w", item.Slug, err)
		}
		for _, slug := range item.Genres {
			var genre models.Genre
			if err := db.Where("slug = ?", slug).First(&genre).Error; err != nil {
				return fmt.Errorf("genre %s untuk game %s tidak ditemukan: %w", slug, item.Slug, err)
			}

			if err := db.Model(&game).Association("Genres").Append(&genre); err != nil {
				return fmt.Errorf("gagal menghubungkan genre %s ke %s: %w", slug, item.Slug, err)
			}
		}

		for _, slug := range item.Tags {
			var tag models.Tag
			if err := db.Where("slug = ?", slug).First(&tag).Error; err != nil {
				return fmt.Errorf("tag %s untuk game %s tidak ditemukan: %w", slug, item.Slug, err)
			}

			if err := db.Model(&game).Association("Tags").Append(&tag); err != nil {
				return fmt.Errorf("gagal menghubungkan tag %s ke %s: %w", slug, item.Slug, err)
			}
		}
	}

	return nil
}
