package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GameHandler struct{}

func NewGameHandler() *GameHandler {
	return &GameHandler{}
}

// GetGames menampilkan katalog game publik dengan filter dan pagination.
func (h *GameHandler) GetGames(c *gin.Context) {
	db := database.DB.Model(&models.Game{}).
		Where("games.status = ?", "published")

	// Pencarian nama, developer, dan publisher.
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		search := "%" + q + "%"
		db = db.Where(
			"games.name LIKE ? OR games.developer LIKE ? OR games.publisher LIKE ?",
			search, search, search,
		)
	}

	// Filter genre berdasarkan slug.
	if genre := strings.TrimSpace(c.Query("genre")); genre != "" {
		db = db.Joins(
			"JOIN game_genres ON game_genres.game_id = games.id",
		).Joins(
			"JOIN genres ON genres.id = game_genres.genre_id",
		).Where("genres.slug = ?", genre)
	}

	// Filter tag berdasarkan slug.
	if tag := strings.TrimSpace(c.Query("tag")); tag != "" {
		db = db.Joins(
			"JOIN game_tags ON game_tags.game_id = games.id",
		).Joins(
			"JOIN tags ON tags.id = game_tags.tag_id",
		).Where("tags.slug = ?", tag)
	}

	// Filter harga minimum.
	if minPrice := c.Query("min_price"); minPrice != "" {
		value, err := strconv.ParseUint(minPrice, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "min_price tidak valid"})
			return
		}
		db = db.Where(
			"CASE WHEN games.discount_price > 0 THEN games.discount_price ELSE games.price END >= ?",
			value,
		)
	}

	// Filter harga maksimum.
	if maxPrice := c.Query("max_price"); maxPrice != "" {
		value, err := strconv.ParseUint(maxPrice, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "max_price tidak valid"})
			return
		}
		db = db.Where(
			"CASE WHEN games.discount_price > 0 THEN games.discount_price ELSE games.price END <= ?",
			value,
		)
	}

	// Filter game gratis.
	if isFree := c.Query("is_free"); isFree != "" {
		switch isFree {
		case "true":
			db = db.Where("games.is_free = ?", true)
		case "false":
			db = db.Where("games.is_free = ?", false)
		default:
			c.JSON(http.StatusBadRequest, gin.H{"message": "is_free harus true atau false"})
			return
		}
	}

	// Filter game unggulan.
	if featured := c.Query("featured"); featured == "true" {
		db = db.Where("games.is_featured = ?", true)
	}

	// Pagination.
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "12"))
	if err != nil || limit < 1 {
		limit = 12
	}
	if limit > 50 {
		limit = 50
	}

	var total int64
	if err := db.Distinct("games.id").Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghitung katalog game"})
		return
	}

	// Sorting.
	switch c.DefaultQuery("sort", "latest") {
	case "latest":
		db = db.Order("games.created_at DESC")
	case "popular":
		db = db.Order("games.rating_count DESC").Order("games.rating_average DESC")
	case "price_asc":
		db = db.Order("CASE WHEN games.discount_price > 0 THEN games.discount_price ELSE games.price END ASC")
	case "price_desc":
		db = db.Order("CASE WHEN games.discount_price > 0 THEN games.discount_price ELSE games.price END DESC")
	case "name":
		db = db.Order("games.name ASC")
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter sort tidak valid"})
		return
	}

	var games []models.Game
	if err := db.
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Distinct("games.*").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&games).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil katalog game"})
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

// GetFeaturedGames menampilkan game unggulan.
func (h *GameHandler) GetFeaturedGames(c *gin.Context) {
	var games []models.Game

	err := database.DB.
		Where("status = ? AND is_featured = ?", "published", true).
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Order("created_at DESC").
		Limit(10).
		Find(&games).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil game unggulan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": games})
}

// GetGameDetail menampilkan detail game berdasarkan slug.
func (h *GameHandler) GetGameDetail(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))

	var game models.Game

	err := database.DB.
		Where("slug = ? AND status = ?", slug, "published").
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Preload("Requirements").
		First(&game).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail game"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": game})
}

// GetGenres menampilkan seluruh genre.
func (h *GameHandler) GetGenres(c *gin.Context) {
	var genres []models.Genre

	if err := database.DB.Order("name ASC").Find(&genres).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil genre"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": genres})
}

// GetTags menampilkan seluruh tag.
func (h *GameHandler) GetTags(c *gin.Context) {
	var tags []models.Tag

	if err := database.DB.Order("name ASC").Find(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil tag"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": tags})
}
