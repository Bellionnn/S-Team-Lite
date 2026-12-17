package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
		Preload("Game.BaseGame").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&games).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Game Library"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": games})
}

func (h *GameLibraryHandler) GrantOwnership(userID, gameID uint) error {
	var game models.Game
	if err := database.DB.Select("id, content_type").First(&game, gameID).Error; err != nil {
		return err
	}
	if game.IsDemo() {
		return errors.New("Demo tidak dapat diberikan sebagai kepemilikan game penuh")
	}

	var existing models.GameLibrary
	err := database.DB.Where("user_id = ? AND game_id = ?", userID, gameID).First(&existing).Error
	if err == nil {
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	library := models.GameLibrary{
		UserID: userID,
		GameID: gameID,
	}
	return database.DB.Create(&library).Error
}

func (h *GameLibraryHandler) ClaimFreeGame(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		GameID uint `json:"game_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil || input.GameID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data game tidak valid"})
		return
	}

	var game models.Game
	if err := database.DB.
		Where("id = ? AND status = ?", input.GameID, "published").
		First(&game).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan atau belum dipublikasikan"})
		return
	}

	if game.IsDemo() {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Demo tidak dapat diklaim sebagai game penuh. Gunakan endpoint Demo."})
		return
	}

	if !game.IsFree {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Game ini bukan game gratis dan tidak dapat diklaim langsung"})
		return
	}

	var existing models.GameLibrary
	alreadyOwned := false
	if err := database.DB.
		Where("user_id = ? AND game_id = ?", userID, input.GameID).
		First(&existing).Error; err == nil {
		alreadyOwned = true
	} else if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa kepemilikan game"})
		return
	}

	if !alreadyOwned {
		if err := h.GrantOwnership(userID, input.GameID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengklaim game gratis"})
			return
		}
	}

	var libraryItem models.GameLibrary
	if err := database.DB.
		Preload("Game").
		Where("user_id = ? AND game_id = ?", userID, input.GameID).
		First(&libraryItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Game Library"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Game gratis berhasil diklaim",
		"data":          libraryItem,
		"already_owned": alreadyOwned,
	})
}

// AddDemoToLibrary menambahkan Demo ke Library pengguna tanpa pembayaran.
// Endpoint ini idempotent: baris Library untuk Demo yang sama tidak dibuat dua kali.
func (h *GameLibraryHandler) AddDemoToLibrary(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		DemoGameID uint `json:"demo_game_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.DemoGameID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data Demo tidak valid"})
		return
	}

	var demo models.Game
	if err := database.DB.
		Where("id = ? AND content_type = ? AND status = ?", input.DemoGameID, models.GameContentTypeDemo, "published").
		First(&demo).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Demo tidak ditemukan atau belum tersedia"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Demo"})
		return
	}

	if demo.BaseGameID == nil || *demo.BaseGameID == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Relasi Demo dengan game utama tidak valid"})
		return
	}

	var baseGame models.Game
	if err := database.DB.
		Select("id").
		Where("id = ? AND "+fullGameContentTypeCondition+" AND status = ?", *demo.BaseGameID, "published").
		First(&baseGame).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Relasi Demo dengan game utama tidak valid"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa game utama Demo"})
		return
	}

	result := database.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "game_id"}},
		DoNothing: true,
	}).Create(&models.GameLibrary{
		UserID: userID,
		GameID: demo.ID,
	})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan Demo ke Library"})
		return
	}
	alreadyAdded := result.RowsAffected == 0

	var libraryItem models.GameLibrary
	if err := database.DB.
		Preload("Game").
		Preload("Game.BaseGame").
		Where("user_id = ? AND game_id = ?", userID, demo.ID).
		First(&libraryItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Game Library"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Demo berhasil ditambahkan ke Library",
		"data":          libraryItem,
		"already_added": alreadyAdded,
	})
}

// RemoveDemoFromLibrary menghapus hanya baris Library milik pengguna untuk
// Demo tertentu. Kepemilikan game utama tidak tersentuh karena memakai GameID berbeda.
func (h *GameLibraryHandler) RemoveDemoFromLibrary(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	demoID, err := strconv.ParseUint(c.Param("demoId"), 10, 64)
	if err != nil || demoID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID Demo tidak valid"})
		return
	}

	var demo models.Game
	if err := database.DB.Select("id, content_type").First(&demo, demoID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Demo tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Demo"})
		return
	}
	if !demo.IsDemo() {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Game ini bukan Demo"})
		return
	}

	result := database.DB.
		Where("user_id = ? AND game_id = ?", userID, demo.ID).
		Delete(&models.GameLibrary{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus Demo dari Library"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Demo tidak ditemukan di Library Anda"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Demo berhasil dihapus dari Library"})
}
