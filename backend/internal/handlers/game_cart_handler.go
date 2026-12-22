package handlers

import (
	"net/http"
	"strconv"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GameCartHandler struct{}

func NewGameCartHandler() *GameCartHandler {
	return &GameCartHandler{}
}

func (h *GameCartHandler) GetCart(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var items []models.GameCartItem
	if err := database.DB.
		Preload("Game").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil keranjang game"})
		return
	}

	// Isi harga efektif (termasuk seasonal sale) agar keranjang dan checkout
	// menampilkan angka yang sama dengan katalog.
	games := make([]models.Game, 0, len(items))
	itemGameIndexes := make([]int, 0, len(items))
	for i := range items {
		if items[i].Game == nil {
			continue
		}
		games = append(games, *items[i].Game)
		itemGameIndexes = append(itemGameIndexes, i)
	}
	attachGamePricing(games, time.Now())
	for i, itemIndex := range itemGameIndexes {
		priced := games[i]
		items[itemIndex].Game = &priced
	}

	var subtotal uint64
	for _, item := range items {
		if item.Game == nil {
			continue
		}
		subtotal += effectiveGamePrice(item.Game, time.Now()) * uint64(item.Quantity)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     items,
		"subtotal": subtotal,
	})
}

func (h *GameCartHandler) AddToCart(c *gin.Context) {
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
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Demo tidak dapat dibeli. Tambahkan Demo ke Library tanpa pembayaran."})
		return
	}

	if game.IsFree {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Game gratis tidak masuk keranjang. Klaim langsung dari halaman game."})
		return
	}

	var owned models.GameLibrary
	if err := database.DB.
		Where("user_id = ? AND game_id = ?", userID, input.GameID).
		First(&owned).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Game ini sudah ada di Library kamu"})
		return
	} else if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa kepemilikan game"})
		return
	}

	var existing models.GameCartItem
	if err := database.DB.
		Where("user_id = ? AND game_id = ?", userID, input.GameID).
		First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Game ini sudah ada di keranjang"})
		return
	} else if err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa keranjang"})
		return
	}

	item := models.GameCartItem{
		UserID:   userID,
		GameID:   input.GameID,
		Quantity: 1,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Game sudah ada di keranjang atau gagal ditambahkan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil ditambahkan ke keranjang"})
}
func (h *GameCartHandler) UpdateQuantity(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID keranjang tidak valid"})
		return
	}

	var input struct {
		Quantity int `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Quantity < 1 || input.Quantity > 99 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Jumlah harus antara 1 sampai 99"})
		return
	}

	result := database.DB.Model(&models.GameCartItem{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("quantity", input.Quantity)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah jumlah game"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Item keranjang tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Jumlah game berhasil diperbarui"})
}

func (h *GameCartHandler) DeleteCartItem(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID keranjang tidak valid"})
		return
	}

	result := database.DB.
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&models.GameCartItem{})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus game dari keranjang"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Item keranjang tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil dihapus dari keranjang"})
}
