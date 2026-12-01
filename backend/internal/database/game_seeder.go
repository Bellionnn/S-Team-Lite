package database

import (
	"ecommerce-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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

	return nil
}
