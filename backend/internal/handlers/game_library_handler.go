package handlers

import (
	"net/http"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
)

type GameLibraryHandler struct{}

func NewGameLibraryHandler() *GameLibraryHandler {
	return &GameLibraryHandler{}
}

func (h *GameLibraryHandler) GetLibrary(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var games []models.GameLibrary
	if err := database.DB.
		Preload("Game").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&games).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Game Library"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": games})
}
