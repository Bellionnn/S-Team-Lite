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

type AdminTagHandler struct{}

func NewAdminTagHandler() *AdminTagHandler {
	return &AdminTagHandler{}
}

type AdminTagInput struct {
	Name string `json:"name" binding:"required"`
	Slug string `json:"slug"`
}

type AdminTagResponse struct {
	models.Tag
	GamesCount int64 `json:"games_count"`
}

func normalizeTagSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	var result strings.Builder
	lastHyphen := false

	for _, char := range value {
		if char >= 'a' && char <= 'z' ||
			char >= '0' && char <= '9' {
			result.WriteRune(char)
			lastHyphen = false
		} else if char >= 'a' && char <= 'z' ||
			char >= '0' && char <= '9' {
			result.WriteRune(char)
		} else if !lastHyphen && result.Len() > 0 {
			result.WriteByte('-')
			lastHyphen = true
		}
	}

	return strings.Trim(result.String(), "-")
}

func validateTagInput(input *AdminTagInput) string {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.TrimSpace(input.Slug)

	if input.Name == "" {
		return "Nama tag wajib diisi"
	}

	if input.Slug == "" {
		input.Slug = normalizeTagSlug(input.Name)
	} else {
		input.Slug = normalizeTagSlug(input.Slug)
	}

	if input.Slug == "" {
		return "Slug tag tidak valid"
	}

	return ""
}

func tagExistsError(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "duplicate")
}

func (h *AdminTagHandler) GetTags(c *gin.Context) {
	var tags []models.Tag

	query := database.DB.Model(&models.Tag{})

	if search := strings.TrimSpace(c.Query("q")); search != "" {
		query = query.Where(
			"name LIKE ? OR slug LIKE ?",
			"%"+search+"%",
			"%"+search+"%",
		)
	}

	if err := query.Order("name ASC").Find(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data tag",
		})
		return
	}

	result := make([]AdminTagResponse, 0, len(tags))

	for _, tag := range tags {
		count := database.DB.Model(&tag).
			Association("Games").Count()

		result = append(result, AdminTagResponse{
			Tag:        tag,
			GamesCount: count,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"total": len(result),
	})
}

func (h *AdminTagHandler) CreateTag(c *gin.Context) {
	var input AdminTagInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Data tag tidak valid",
		})
		return
	}

	if message := validateTagInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": message,
		})
		return
	}

	tag := models.Tag{
		Name: input.Name,
		Slug: input.Slug,
	}

	if err := database.DB.Create(&tag).Error; err != nil {
		if tagExistsError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Nama slug tag sudah digunakan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal membuat tag",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Tag berhasil dibuat",
		"data":    tag,
	})
}

func (h *AdminTagHandler) UpdateTag(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID tag tidak valid",
		})
		return
	}

	var tag models.Tag
	if err := database.DB.First(&tag, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Tag tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data tag",
		})
		return
	}

	var input AdminTagInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Data tag tidak valid",
		})
		return
	}

	if message := validateTagInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": message,
		})
		return
	}

	tag.Name = input.Name
	tag.Slug = input.Slug

	if err := database.DB.Save(&tag).Error; err != nil {
		if tagExistsError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Slug tag sudah digunakan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal memperbarui tag",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tag berhasil diperbarui",
		"data":    tag,
	})
}

func (h *AdminTagHandler) DeleteTag(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID tag tidak valid",
		})
		return
	}

	var tag models.Tag
	if err := database.DB.First(&tag, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Tag tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data tag",
		})
		return
	}

	count := database.DB.Model(&tag).
		Association("Games").Count()

	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"error":       "Tag tidak dapat dihapus karena masih digunakan oleh game",
			"games_count": count,
		})
		return
	}

	if err := database.DB.Delete(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menghapus tag",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tag berhasil dihapus",
	})
}
