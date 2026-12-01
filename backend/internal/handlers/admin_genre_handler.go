package handlers

import (
	"net/http"
	"strings"
	"unicode"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminGenreHandler struct{}

func NewAdminGenreHandler() *AdminGenreHandler {
	return &AdminGenreHandler{}
}

type AdminGenreInput struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type AdminGenreResponse struct {
	models.Genre
	GamesCount int64 `json:"games_count"`
}

func normalizeGenreSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	var result strings.Builder
	lastDash := false

	for _, char := range value {
		switch {
		case unicode.IsLetter(char), unicode.IsDigit(char):
			result.WriteRune(char)
			lastDash = false
		case !lastDash && result.Len() > 0:
			result.WriteByte('-')
			lastDash = true
		}
	}

	return strings.Trim(result.String(), "-")
}

func validateGenreInput(input *AdminGenreInput) string {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" {
		return "Nama genre wajib diisi"
	}

	if input.Slug == "" {
		input.Slug = normalizeGenreSlug(input.Name)
	} else {
		input.Slug = normalizeGenreSlug(input.Slug)
	}

	if input.Slug == "" {
		return "Slug genre tidak valid"
	}

	return ""
}

// GET /api/admin/genres
func (h *AdminGenreHandler) GetGenres(c *gin.Context) {
	var genres []models.Genre

	query := database.DB.Model(&models.Genre{})

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		search := "%" + q + "%"
		query = query.Where("name LIKE ? OR slug LIKE ?", search, search)
	}

	if err := query.Order("name ASC").Find(&genres).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil daftar genre",
		})
		return
	}

	data := make([]AdminGenreResponse, 0, len(genres))

	for _, genre := range genres {
		count := database.DB.Model(&genre).Association("Games").Count()

		data = append(data, AdminGenreResponse{
			Genre:      genre,
			GamesCount: count,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

// POST /api/admin/genres
func (h *AdminGenreHandler) CreateGenre(c *gin.Context) {
	var input AdminGenreInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Format data genre tidak valid",
		})
		return
	}

	if message := validateGenreInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	genre := models.Genre{
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
	}

	if err := database.DB.Create(&genre).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Nama slug genre sudah digunakan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal membuat genre",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Genre berhasil dibuat",
		"data":    genre,
	})
}

// PUT /api/admin/genres/:id
func (h *AdminGenreHandler) UpdateGenre(c *gin.Context) {
	var genre models.Genre

	if err := database.DB.First(&genre, c.Param("id")).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Genre tidak ditemukan"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil genre",
		})
		return
	}

	var input AdminGenreInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Format data genre tidak valid",
		})
		return
	}

	if message := validateGenreInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	genre.Name = input.Name
	genre.Slug = input.Slug
	genre.Description = input.Description

	if err := database.DB.Save(&genre).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Slug genre sudah digunakan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal memperbarui genre",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Genre berhasil diperbarui",
		"data":    genre,
	})
}

// DELETE /api/admin/genres/:id
func (h *AdminGenreHandler) DeleteGenre(c *gin.Context) {
	var genre models.Genre

	if err := database.DB.First(&genre, c.Param("id")).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Genre tidak ditemukan"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil genre",
		})
		return
	}

	gameCount := database.DB.Model(&genre).Association("Games").Count()

	if gameCount > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error":       "Genre tidak dapat dihapus karena masih digunakan oleh game",
			"games_count": gameCount,
		})
		return
	}

	if err := database.DB.Delete(&genre).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menghapus genre",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Genre berhasil dihapus",
	})
}
