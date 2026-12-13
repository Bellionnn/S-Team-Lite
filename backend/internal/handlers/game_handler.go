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
	"gorm.io/gorm/clause"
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
	if limit > 500 {
		limit = 500
	}

	var total int64
	if err := db.Session(&gorm.Session{}).Distinct("games.id").Count(&total).Error; err != nil {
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
	if err := db.Session(&gorm.Session{}).
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Preload("Requirements").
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

// gameReviewResponse membatasi data akun yang dikirim melalui endpoint review.
type gameReviewResponse struct {
    ID         uint      `json:"id"`
    GameID     uint      `json:"game_id"`
    Rating     uint8     `json:"rating"`
    ReviewText string    `json:"review_text"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    User       struct {
        ID          uint   `json:"id"`
        Name        string `json:"name"`
        DisplayName string `json:"display_name"`
        Avatar      string `json:"avatar"`
    } `json:"user"`
}

// GetGameReviews menampilkan review untuk game yang dipublikasikan.
func (h *GameHandler) GetGameReviews(c *gin.Context) {
    var game models.Game
    if err := database.DB.Where("slug = ? AND status = ?", c.Param("slug"), "published").First(&game).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil game"})
        return
    }

    var reviews []models.GameReview
    if err := database.DB.Preload("User").Where("game_id = ?", game.ID).
        Order("created_at DESC").Limit(50).Find(&reviews).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil review"})
        return
    }

    data := make([]gameReviewResponse, 0, len(reviews))
    for _, review := range reviews {
        var item gameReviewResponse
        item.ID = review.ID
        item.GameID = review.GameID
        item.Rating = review.Rating
        item.ReviewText = review.ReviewText
        item.CreatedAt = review.CreatedAt
        item.UpdatedAt = review.UpdatedAt
        item.User.ID = review.User.ID
        item.User.Name = review.User.Name
        item.User.DisplayName = review.User.DisplayName
        item.User.Avatar = review.User.Avatar
        data = append(data, item)
    }

    c.JSON(http.StatusOK, gin.H{"data": data})
}

// CreateOrUpdateGameReview membuat atau memperbarui review milik pengguna.
func (h *GameHandler) CreateOrUpdateGameReview(c *gin.Context) {
    userIDValue, ok := c.Get("userID")
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Silakan login terlebih dahulu"})
        return
    }
    userID, ok := userIDValue.(uint)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Identitas pengguna tidak valid"})
        return
    }

    var game models.Game
    if err := database.DB.Where("slug = ? AND status = ?", c.Param("slug"), "published").First(&game).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil game"})
        return
    }

    var input struct {
        Rating     uint8  `json:"rating"`
        ReviewText string `json:"review_text"`
    }
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": "Format review tidak valid"})
        return
    }

    input.ReviewText = strings.TrimSpace(input.ReviewText)
    if input.Rating < 1 || input.Rating > 5 || input.ReviewText == "" || len([]rune(input.ReviewText)) > 5000 {
        c.JSON(http.StatusBadRequest, gin.H{"message": "Rating harus 1-5 dan review wajib diisi maksimal 5000 karakter"})
        return
    }

    review := models.GameReview{
        GameID: game.ID,
        UserID: userID,
        Rating: input.Rating,
        ReviewText: input.ReviewText,
    }

    err := database.DB.Clauses(clause.OnConflict{
        Columns: []clause.Column{{Name: "user_id"}, {Name: "game_id"}},
        DoUpdates: clause.Assignments(map[string]interface{}{
            "rating": input.Rating,
            "review_text": input.ReviewText,
            "updated_at": time.Now(),
        }),
    }).Create(&review).Error
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan review"})
        return
    }

    if err := recalculateGameRating(game.ID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Review tersimpan, tetapi rating game gagal diperbarui"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Review berhasil disimpan"})
}

// DeleteGameReview menghapus review milik pengguna yang sedang login.
func (h *GameHandler) DeleteGameReview(c *gin.Context) {
    userIDValue, ok := c.Get("userID")
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Silakan login terlebih dahulu"})
        return
    }
    userID, ok := userIDValue.(uint)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"message": "Identitas pengguna tidak valid"})
        return
    }

    reviewID, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": "ID review tidak valid"})
        return
    }

    var review models.GameReview
    if err := database.DB.Where("id = ? AND user_id = ?", reviewID, userID).First(&review).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"message": "Review tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil review"})
        return
    }

    if err := database.DB.Delete(&review).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus review"})
        return
    }

    if err := recalculateGameRating(review.GameID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Review terhapus, tetapi rating gagal diperbarui"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Review berhasil dihapus"})
}

// AdminDeleteGameReview menghapus review berdasarkan kewenangan admin.
func (h *GameHandler) AdminDeleteGameReview(c *gin.Context) {
    reviewID, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": "ID review tidak valid"})
        return
    }

    var review models.GameReview
    if err := database.DB.First(&review, reviewID).Error; err != nil {
        if err == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"message": "Review tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil review"})
        return
    }

    if err := database.DB.Delete(&review).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus review"})
        return
    }

    if err := recalculateGameRating(review.GameID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Review terhapus, tetapi rating gagal diperbarui"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Review berhasil dihapus"})
}

// recalculateGameRating menghitung ulang rata-rata dan jumlah review game.
func recalculateGameRating(gameID uint) error {
    var result struct {
        Count   uint
        Average float64
    }

    if err := database.DB.Model(&models.GameReview{}).
        Select("COUNT(*) AS count, COALESCE(AVG(rating), 0) AS average").
        Where("game_id = ?", gameID).Scan(&result).Error; err != nil {
        return err
    }

    return database.DB.Model(&models.Game{}).Where("id = ?", gameID).
        Updates(map[string]interface{}{
            "rating_average": result.Average,
            "rating_count": result.Count,
        }).Error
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
