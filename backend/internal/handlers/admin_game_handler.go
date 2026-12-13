package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminGameHandler struct{}

func NewAdminGameHandler() *AdminGameHandler {
	return &AdminGameHandler{}
}

type AdminGameInput struct {
	Name             string   `json:"name" binding:"required"`
	Slug             string   `json:"slug"`
	ShortDescription string   `json:"short_description"`
	Description      string   `json:"description"`
	Developer        string   `json:"developer"`
	Publisher        string   `json:"publisher"`
	ReleaseDate      *string  `json:"release_date"`
	Price            uint64   `json:"price"`
	DiscountPrice    uint64   `json:"discount_price"`
	Currency         string   `json:"currency"`
	IsFree           bool     `json:"is_free"`
	Status           string   `json:"status"`
	IsFeatured       bool     `json:"is_featured"`
	CoverImageURL    string   `json:"cover_image_url"`
	HeaderImageURL   string   `json:"header_image_url"`
	Platforms        []string `json:"platforms"`
	GenreIDs         []uint   `json:"genre_ids"`
	TagIDs           []uint   `json:"tag_ids"`
}

func normalizeGameSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	return slug
}

func validateGameInput(input *AdminGameInput) string {
	input.Name = strings.TrimSpace(input.Name)

	if input.Name == "" {
		return "Nama game wajib diisi"
	}

	if input.Slug == "" {
		input.Slug = normalizeGameSlug(input.Name)
	} else {
		input.Slug = normalizeGameSlug(input.Slug)
	}

	if input.Slug == "" {
		return "Slug game tidak valid"
	}

	if input.Currency == "" {
		input.Currency = "IDR"
	}

	if input.Currency != "IDR" {
		return "Saat ini hanya mata uang IDR yang didukung"
	}

	if input.IsFree {
		input.Price = 0
		input.DiscountPrice = 0
	} else if input.DiscountPrice > input.Price {
		return "Harga diskon tidak boleh lebih besar dari harga normal"
	}

	if input.Status == "" {
		input.Status = "draft"
	}

	switch input.Status {
	case "draft", "published", "archived":
	default:
		return "Status harus draft, published, atau archived"
	}

	if input.Status == "published" && input.CoverImageURL == "" {
		return "Cover game wajib diisi sebelum diterbitkan"
	}

	return ""
}

func parseGameReleaseDate(value *string) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*value))
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func (h *AdminGameHandler) GetGames(c *gin.Context) {
	var games []models.Game

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	query := database.DB.Model(&models.Game{})

	if status := c.Query("status"); status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		search := "%" + q + "%"
		query = query.Where("name LIKE ? OR developer LIKE ?", search, search)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghitung game"})
		return
	}

	if err := query.
		Preload("Genres").
		Preload("Tags").
		Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&games).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil game"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": games,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (h *AdminGameHandler) GetGame(c *gin.Context) {
	var game models.Game

	err := database.DB.
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Preload("Requirements").
		First(&game, c.Param("id")).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Game tidak ditemukan"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil game"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": game})
}

func (h *AdminGameHandler) CreateGame(c *gin.Context) {
	var input AdminGameInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data game tidak valid"})
		return
	}

	if message := validateGameInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	releaseDate, err := parseGameReleaseDate(input.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Format tanggal rilis harus YYYY-MM-DD",
		})
		return
	}

	game := models.Game{
		Name:             input.Name,
		Slug:             input.Slug,
		ShortDescription: input.ShortDescription,
		Description:      input.Description,
		Developer:        input.Developer,
		Publisher:        input.Publisher,
		Price:            input.Price,
		DiscountPrice:    input.DiscountPrice,
		Currency:         input.Currency,
		IsFree:           input.IsFree,
		Status:           input.Status,
		IsFeatured:       input.IsFeatured,
		CoverImageURL:    input.CoverImageURL,
		HeaderImageURL:   input.HeaderImageURL,
		Platforms:        input.Platforms,
		ReleaseDate:      releaseDate,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&game).Error; err != nil {
			return err
		}

		if len(input.GenreIDs) > 0 {
			var genres []models.Genre
			if err := tx.Where("id IN ?", input.GenreIDs).Find(&genres).Error; err != nil {
				return err
			}
			if len(genres) != len(input.GenreIDs) {
				return gorm.ErrRecordNotFound
			}
			if err := tx.Model(&game).Association("Genres").Replace(&genres); err != nil {
				return err
			}
		}

		if len(input.TagIDs) > 0 {
			var tags []models.Tag
			if err := tx.Where("id IN ?", input.TagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if len(tags) != len(input.TagIDs) {
				return gorm.ErrRecordNotFound
			}
			if err := tx.Model(&game).Association("Tags").Replace(&tags); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal menyimpan game. Periksa slug, genre, dan tag."})
		return
	}

	database.DB.Preload("Genres").Preload("Tags").First(&game, game.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Game berhasil dibuat",
		"data":    game,
	})
}

func (h *AdminGameHandler) UpdateGame(c *gin.Context) {
	var game models.Game

	if err := database.DB.First(&game, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game tidak ditemukan"})
		return
	}

	var input AdminGameInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data game tidak valid"})
		return
	}

	if message := validateGameInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	releaseDate, err := parseGameReleaseDate(input.ReleaseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Format tanggal rilis harus YYYY-MM-DD",
		})
		return
	}

	game.Name = input.Name
	game.Slug = input.Slug
	game.ShortDescription = input.ShortDescription
	game.Description = input.Description
	game.Developer = input.Developer
	game.Publisher = input.Publisher
	game.Price = input.Price
	game.DiscountPrice = input.DiscountPrice
	game.Currency = input.Currency
	game.IsFree = input.IsFree
	game.Status = input.Status
	game.IsFeatured = input.IsFeatured
	game.CoverImageURL = input.CoverImageURL
	game.HeaderImageURL = input.HeaderImageURL
	game.Platforms = input.Platforms
	game.ReleaseDate = releaseDate

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&game).Error; err != nil {
			return err
		}

		var genres []models.Genre
		if len(input.GenreIDs) > 0 {
			if err := tx.Where("id IN ?", input.GenreIDs).Find(&genres).Error; err != nil {
				return err
			}
			if len(genres) != len(input.GenreIDs) {
				return gorm.ErrRecordNotFound
			}
		}
		if err := tx.Model(&game).Association("Genres").Replace(&genres); err != nil {
			return err
		}

		var tags []models.Tag
		if len(input.TagIDs) > 0 {
			if err := tx.Where("id IN ?", input.TagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if len(tags) != len(input.TagIDs) {
				return gorm.ErrRecordNotFound
			}
		}
		if err := tx.Model(&game).Association("Tags").Replace(&tags); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal memperbarui game. Periksa slug, genre, dan tag."})
		return
	}

	database.DB.Preload("Genres").Preload("Tags").First(&game, game.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Game berhasil diperbarui",
		"data":    game,
	})
}

func (h *AdminGameHandler) UpdateGameStatus(c *gin.Context) {
	var input struct {
		Status    *string  `json:"status"`
		Platforms []string `json:"platforms"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data tidak valid"})
		return
	}
	var game models.Game
	if err := database.DB.First(&game, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game tidak ditemukan"})
		return
	}
	updates := map[string]interface{}{}
	if input.Status != nil {
		switch *input.Status {
		case "draft", "published", "archived":
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak valid"})
			return
		}
		if *input.Status == "published" && strings.TrimSpace(game.CoverImageURL) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Game harus memiliki cover sebelum diterbitkan"})
			return
		}
		updates["status"] = *input.Status
	}
	if input.Platforms != nil {
		for _, platform := range input.Platforms {
			switch platform {
			case "windows", "mac", "linux", "vr":
			default:
				c.JSON(http.StatusBadRequest, gin.H{"error": "Platform tidak valid"})
				return
			}
		}
		game.Platforms = input.Platforms
		updates["platforms"] = game.Platforms
	}
	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tidak ada data untuk diperbarui"})
		return
	}
	if err := database.DB.Model(&game).Select("Status", "Platforms").Updates(game).Error; err != nil {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil diperbarui"})
}
func (h *AdminGameHandler) DeleteGame(c *gin.Context) {
	var game models.Game

	if err := database.DB.First(&game, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game tidak ditemukan"})
		return
	}

	// Penghapusan permanen disediakan untuk data yang belum dipakai.
	// Game yang sudah diterbitkan sebaiknya diarsipkan.
	if game.Status == "published" {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Game yang sudah diterbitkan tidak boleh dihapus langsung. Gunakan status archived.",
		})
		return
	}

	if err := database.DB.Delete(&game).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus game"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil dihapus"})
}
