package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

type WishlistHandler struct{}

func NewWishlistHandler() *WishlistHandler {
	return &WishlistHandler{}
}

type wishlistGameResponse struct {
	models.Game
	WishlistCreatedAt time.Time `json:"wishlist_created_at"`
}

func (h *WishlistHandler) GetWishlist(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var games []models.Game
	err := database.DB.Model(&models.Game{}).
		Joins("JOIN game_wishlists ON game_wishlists.game_id = games.id").
		Where("game_wishlists.user_id = ? AND games.status = ?", userID, "published").
		Where(fullGameContentTypeCondition).
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Order("game_wishlists.created_at DESC").
		Find(&games).Error

	if err != nil {
		log.Printf("GetWishlist database error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Wishlist"})
		return
	}

	// Samakan harga efektif (seasonal sale/diskon reguler) dengan katalog.
	attachGamePricing(games, time.Now())

	var entries []models.GameWishlist
	if len(games) > 0 {
		gameIDs := make([]uint, len(games))
		for i, game := range games {
			gameIDs[i] = game.ID
		}

		if err := database.DB.
			Where("user_id = ? AND game_id IN ?", userID, gameIDs).
			Find(&entries).Error; err != nil {
			log.Printf("GetWishlist dates error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil Wishlist"})
			return
		}
	}

	dates := make(map[uint]time.Time, len(entries))
	for _, entry := range entries {
		dates[entry.GameID] = entry.CreatedAt
	}

	response := make([]wishlistGameResponse, 0, len(games))
	for _, game := range games {
		response = append(response, wishlistGameResponse{
			Game:              game,
			WishlistCreatedAt: dates[game.ID],
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *WishlistHandler) AddToWishlist(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	parsedID, err := strconv.ParseUint(c.Param("gameId"), 10, 64)
	if err != nil || parsedID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID game tidak valid"})
		return
	}

	gameID := uint(parsedID)

	var game models.Game
	if err := database.DB.
		Where("id = ? AND status = ?", gameID, "published").
		First(&game).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
		return
	}

	if game.IsDemo() {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Demo tidak dapat ditambahkan ke Wishlist"})
		return
	}

	item := models.GameWishlist{UserID: userID, GameID: gameID}
	if err := database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke Wishlist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil ditambahkan ke Wishlist"})
}

func (h *WishlistHandler) RemoveFromWishlist(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	parsedID, err := strconv.ParseUint(c.Param("gameId"), 10, 64)
	if err != nil || parsedID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID game tidak valid"})
		return
	}

	result := database.DB.
		Where("user_id = ? AND game_id = ?", userID, uint(parsedID)).
		Delete(&models.GameWishlist{})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus game dari Wishlist"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan di Wishlist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil dihapus dari Wishlist"})
}
