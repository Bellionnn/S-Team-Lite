package handlers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminGameMediaHandler struct{}

func NewAdminGameMediaHandler() *AdminGameMediaHandler {
	return &AdminGameMediaHandler{}
}

type AdminGameMediaInput struct {
	MediaType    string `json:"media_type" binding:"required"`
	URL          string `json:"url" binding:"required"`
	ThumbnailURL string `json:"thumbnail_url"`
	Caption      string `json:"caption"`
	SortOrder    int    `json:"sort_order"`
	IsPrimary    bool   `json:"is_primary"`
}

type AdminGameMediaOrderInput struct {
	SortOrder int `json:"sort_order"`
}

func parseMediaID(value string) (uint, bool) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}

	return uint(id), true
}

func isValidMediaURL(value string) bool {
	value = strings.TrimSpace(value)

	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return false
	}

	return (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Host != ""
}

func validateGameMediaInput(input *AdminGameMediaInput) string {
	input.MediaType = strings.ToLower(strings.TrimSpace(input.MediaType))
	input.URL = strings.TrimSpace(input.URL)
	input.ThumbnailURL = strings.TrimSpace(input.ThumbnailURL)
	input.Caption = strings.TrimSpace(input.Caption)

	switch input.MediaType {
	case "screenshot", "trailer", "cover", "header", "other":
	default:
		return "Tipe media harus screenshot, trailer, cover, header, atau other"
	}

	if !isValidMediaURL(input.URL) {
		return "URL media harus berupa URL HTTP atau HTTPS yang valid"
	}

	if input.ThumbnailURL != "" && !isValidMediaURL(input.ThumbnailURL) {
		return "Thumbnail URL harus berupa URL HTTP atau HTTPS yang valid"
	}

	if input.SortOrder < 0 {
		return "Urutan media tidak boleh negatif"
	}

	return ""
}

func (h *AdminGameMediaHandler) GetGameMedia(c *gin.Context) {
	gameID, ok := parseMediaID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID game tidak valid",
		})
		return
	}

	var game models.Game
	if err := database.DB.First(&game, gameID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Game tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data game",
		})
		return
	}

	var media []models.GameMedia
	if err := database.DB.
		Where("game_id = ?", gameID).
		Order("sort_order ASC").
		Order("id ASC").
		Find(&media).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil media game",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  media,
		"total": len(media),
	})
}

func (h *AdminGameMediaHandler) CreateGameMedia(c *gin.Context) {
	gameID, ok := parseMediaID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID game tidak valid",
		})
		return
	}

	var input AdminGameMediaInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Data media tidak valid",
		})
		return
	}

	if message := validateGameMediaInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": message,
		})
		return
	}

	media := models.GameMedia{
		GameID:       gameID,
		MediaType:    input.MediaType,
		URL:          input.URL,
		ThumbnailURL: input.ThumbnailURL,
		Caption:      input.Caption,
		SortOrder:    input.SortOrder,
		IsPrimary:    input.IsPrimary,
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var game models.Game
		if err := tx.First(&game, gameID).Error; err != nil {
			return err
		}

		if media.IsPrimary {
			if err := tx.Model(&models.GameMedia{}).
				Where("game_id = ?", gameID).
				Update("is_primary", false).Error; err != nil {
				return err
			}
		}

		return tx.Create(&media).Error
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Game tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menambahkan media game",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Media game berhasil ditambahkan",
		"data":    media,
	})
}

func (h *AdminGameMediaHandler) UpdateGameMedia(c *gin.Context) {
	mediaID, ok := parseMediaID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID media tidak valid",
		})
		return
	}

	var input AdminGameMediaInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Data media tidak valid",
		})
		return
	}

	if message := validateGameMediaInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": message,
		})
		return
	}

	var media models.GameMedia

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&media, mediaID).Error; err != nil {
			return err
		}

		if input.IsPrimary {
			if err := tx.Model(&models.GameMedia{}).
				Where("game_id = ? AND id <> ?", media.GameID, mediaID).
				Update("is_primary", false).Error; err != nil {
				return err
			}
		}

		media.MediaType = input.MediaType
		media.URL = input.URL
		media.ThumbnailURL = input.ThumbnailURL
		media.Caption = input.Caption
		media.SortOrder = input.SortOrder
		media.IsPrimary = input.IsPrimary

		return tx.Save(&media).Error
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Media tidak ditemukan",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal memperbarui media game",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Media game berhasil diperbarui",
		"data":    media,
	})
}

func (h *AdminGameMediaHandler) UpdateGameMediaOrder(c *gin.Context) {
	mediaID, ok := parseMediaID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID media tidak valid",
		})
		return
	}

	var input AdminGameMediaOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Data urutan media tidak valid",
		})
		return
	}

	if input.SortOrder < 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Urutan media tidak boleh negatif",
		})
		return
	}

	result := database.DB.Model(&models.GameMedia{}).
		Where("id = ?", mediaID).
		Update("sort_order", input.SortOrder)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengubah urutan media",
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Media tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Urutan media berhasil diperbarui",
	})
}

func (h *AdminGameMediaHandler) DeleteGameMedia(c *gin.Context) {
	mediaID, ok := parseMediaID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID media tidak valid",
		})
		return
	}

	result := database.DB.Delete(&models.GameMedia{}, mediaID)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal menghapus media game",
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Media tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Media game berhasil dihapus",
	})
}
