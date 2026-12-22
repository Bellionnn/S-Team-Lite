package handlers

import (
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// fullGameContentTypeCondition memilih Full Game dan tetap menganggap data
// lama tanpa content_type (NULL atau string kosong) sebagai Full Game.
const fullGameContentTypeCondition = "(games.content_type = 'full' OR games.content_type IS NULL OR games.content_type = '')"

// isFullGameContentType menganggap content_type kosong sebagai Full Game.
func isFullGameContentType(contentType string) bool {
	normalized := strings.ToLower(strings.TrimSpace(contentType))
	return normalized == "" || normalized == models.GameContentTypeFull
}

type GameHandler struct{}

func NewGameHandler() *GameHandler {
	return &GameHandler{}
}

// effectivePriceExpression menghitung harga efektif di SQL dengan prioritas
// yang sama seperti effectiveGamePrice: gratis = 0, seasonal sale aktif
// menggantikan diskon reguler (tidak ditumpuk), lalu diskon reguler.
const effectivePriceExpression = `CAST(CASE
	WHEN games.is_free = 1 OR games.price = 0 THEN 0
	ELSE COALESCE(
		(SELECT MIN(CASE
			WHEN ss.discount_type = 'fixed' THEN GREATEST(CAST(games.price AS SIGNED) - CAST(ss.discount_value AS SIGNED), 0)
			ELSE GREATEST(CAST(games.price AS SIGNED) - LEAST(
				FLOOR(LEAST(ss.discount_value, 100) * CAST(games.price AS SIGNED) / 100),
				IF(ss.max_discount_amount > 0, ss.max_discount_amount, games.price)
			), 0)
		END)
		FROM seasonal_sale_games ssg
		JOIN seasonal_sales ss ON ss.id = ssg.seasonal_sale_id
		WHERE ssg.game_id = games.id
		  AND ss.status = 'published'
		  AND ss.starts_at <= NOW(3)
		  AND ss.ends_at >= NOW(3)),
		CASE WHEN games.discount_price > 0 AND games.discount_price < games.price THEN games.discount_price ELSE games.price END
	)
END AS UNSIGNED)`

// GetGames menampilkan katalog game publik dengan filter dan pagination.
func (h *GameHandler) GetGames(c *gin.Context) {
	effectivePrice := effectivePriceExpression
	db := database.DB.Model(&models.Game{}).
		Where("games.status = ?", "published").
		Where(fullGameContentTypeCondition)

	// Pencarian nama, developer, dan publisher.
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		search := "%" + q + "%"
		db = db.Where(
			"(games.name LIKE ? OR games.developer LIKE ? OR games.publisher LIKE ?)",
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

	// Filter developer / publisher (nama studio persis).
	if developer := strings.TrimSpace(c.Query("developer")); developer != "" {
		db = db.Where("TRIM(games.developer) = ?", developer)
	}
	if publisher := strings.TrimSpace(c.Query("publisher")); publisher != "" {
		db = db.Where("TRIM(games.publisher) = ?", publisher)
	}

	// Filter status rilis (upcoming / released).
	if releaseStatus := strings.TrimSpace(c.Query("release_status")); releaseStatus != "" {
		switch releaseStatus {
		case "upcoming":
			db = db.Where("games.release_date IS NOT NULL AND games.release_date > ?", time.Now())
		case "released":
			db = db.Where("games.release_date IS NOT NULL AND games.release_date <= ?", time.Now())
		default:
			c.JSON(http.StatusBadRequest, gin.H{"message": "release_status harus upcoming atau released"})
			return
		}
	}

	// Filter game yang dirilis dalam N hari terakhir.
	if rawDays := strings.TrimSpace(c.Query("released_days")); rawDays != "" {
		days, err := strconv.Atoi(rawDays)
		if err != nil || days < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "released_days tidak valid"})
			return
		}
		now := time.Now()
		db = db.Where("games.release_date IS NOT NULL AND games.release_date <= ? AND games.release_date >= ?", now, now.AddDate(0, 0, -days))
	}

	// Filter harga minimum.
	if minPrice := c.Query("min_price"); minPrice != "" {
		value, err := strconv.ParseUint(minPrice, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "min_price tidak valid"})
			return
		}
		db = db.Where(
			effectivePrice+" >= ?",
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
			effectivePrice+" <= ?",
			value,
		)
	}

	// Filter harga efektif di bawah nilai tertentu (strictly less than).
	if belowPrice := c.Query("below_price"); belowPrice != "" {
		value, err := strconv.ParseUint(belowPrice, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "below_price tidak valid"})
			return
		}
		db = db.Where(
			effectivePrice+" < ?",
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

	// Filter platform (windows, mac, linux, vr).
	if platform := strings.TrimSpace(c.Query("platform")); platform != "" {
		db = db.Where("JSON_CONTAINS(games.platforms, ?)", `"`+platform+`"`)
	}

	// Filter rating minimum.
	if minRating := c.Query("min_rating"); minRating != "" {
		value, err := strconv.ParseFloat(minRating, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "min_rating tidak valid"})
			return
		}
		db = db.Where("games.rating_average >= ?", value)
	}

	// Filter game diskon (harga efektif lebih rendah dari harga dasar).
	if onSale := c.Query("on_sale"); onSale == "true" {
		db = db.Where("games.is_free = ? AND "+effectivePrice+" > 0 AND "+effectivePrice+" < games.price", false)
	} else if onSale != "" && onSale != "false" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "on_sale harus true atau false"})
		return
	}

	// Pagination.
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "24"))
	if err != nil || limit < 1 {
		limit = 24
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
		db = db.Order("games.created_at DESC").Order("games.id DESC")
	case "release_date", "release_date_desc":
		db = db.Order("games.release_date IS NULL ASC").Order("games.release_date DESC").Order("games.name ASC")
	case "release_date_asc":
		db = db.Order("games.release_date IS NULL ASC").Order("games.release_date ASC").Order("games.name ASC")
	case "popular":
		db = db.Order("games.rating_count DESC").Order("games.rating_average DESC").Order("games.name ASC")
	case "price_asc":
		db = db.Order(effectivePrice + " ASC").Order("games.name ASC")
	case "price_desc":
		db = db.Order(effectivePrice + " DESC").Order("games.name ASC")
	case "rating":
		db = db.Order("games.rating_average DESC").Order("games.rating_count DESC").Order("games.name ASC")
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

	attachGamePricing(games, time.Now())

	// Add is_owned field for authenticated users
	if userID, exists := c.Get("userID"); exists {
		ownedGameIDs := make(map[uint]bool)
		var libraryItems []models.GameLibrary
		gameIDs := make([]uint, len(games))
		for i, g := range games {
			gameIDs[i] = g.ID
		}
		if len(gameIDs) > 0 {
			database.DB.Where("user_id = ? AND game_id IN ?", userID.(uint), gameIDs).Find(&libraryItems)
			for _, item := range libraryItems {
				ownedGameIDs[item.GameID] = true
			}
			for i := range games {
				games[i].IsOwned = ownedGameIDs[games[i].ID]
			}
		}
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
		Where("games.status = ? AND games.is_featured = ?", "published", true).
		Where(fullGameContentTypeCondition).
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

	// Featured memakai aturan harga efektif yang sama dengan katalog dan checkout.
	attachGamePricing(games, time.Now())

	// Add is_owned field for authenticated users
	if userID, exists := c.Get("userID"); exists {
		ownedGameIDs := make(map[uint]bool)
		var libraryItems []models.GameLibrary
		gameIDs := make([]uint, len(games))
		for i, g := range games {
			gameIDs[i] = g.ID
		}
		if len(gameIDs) > 0 {
			database.DB.Where("user_id = ? AND game_id IN ?", userID.(uint), gameIDs).Find(&libraryItems)
			for _, item := range libraryItems {
				ownedGameIDs[item.GameID] = true
			}
			for i := range games {
				games[i].IsOwned = ownedGameIDs[games[i].ID]
			}
		}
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
		Preload("BaseGame").
		First(&game).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail game"})
		return
	}

	// Demo hanya dapat diakses bila game utamanya masih Full Game yang
	// dipublikasikan. Ini menjaga Demo lama tetap tersembunyi bila game
	// utama diarsipkan atau diturunkan statusnya.
	if game.IsDemo() {
		if game.BaseGame == nil ||
			!isFullGameContentType(game.BaseGame.ContentType) ||
			game.BaseGame.Status != "published" {
			c.JSON(http.StatusNotFound, gin.H{"message": "Demo tidak ditemukan"})
			return
		}
	}

	// Tentukan Demo yang benar-benar tersedia untuk game utama.
	var availableDemo *models.Game
	if !game.IsDemo() {
		var demo models.Game
		demoErr := database.DB.
			Where("base_game_id = ? AND content_type = ? AND status = ?", game.ID, models.GameContentTypeDemo, "published").
			First(&demo).Error
		if demoErr == nil {
			availableDemo = &demo
			demoID := demo.ID
			game.DemoAvailable = true
			game.DemoID = &demoID
			game.DemoSlug = demo.Slug
			game.DemoName = demo.Name
		} else if demoErr != gorm.ErrRecordNotFound {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil informasi Demo"})
			return
		}
	}

	// Add is_owned field for authenticated users
	if userID, exists := c.Get("userID"); exists {
		var libraryItem models.GameLibrary
		err := database.DB.Where("user_id = ? AND game_id = ?", userID.(uint), game.ID).First(&libraryItem).Error
		if err == nil {
			game.IsOwned = true
		}

		if availableDemo != nil {
			var demoLibrary models.GameLibrary
			if err := database.DB.Where("user_id = ? AND game_id = ?", userID.(uint), availableDemo.ID).First(&demoLibrary).Error; err == nil {
				game.DemoOwned = true
			}
		}
	}

	// Gunakan sumber perhitungan harga yang sama dengan katalog/checkout.
	gameSlice := []models.Game{game}
	attachGamePricing(gameSlice, time.Now())
	game = gameSlice[0]

	c.JSON(http.StatusOK, gin.H{"data": game})
}

type genreWithStats struct {
	ID            uint      `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   string    `json:"description"`
	GameCount     int64     `json:"game_count"`
	CoverImageURL string    `json:"cover_image_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// GetGenres menampilkan seluruh genre beserta jumlah game Full Game published.
func (h *GameHandler) GetGenres(c *gin.Context) {
	var genres []genreWithStats
	query := `SELECT gr.id, gr.name, gr.slug, gr.description,
		(SELECT COUNT(*) FROM game_genres gg JOIN games g ON g.id = gg.game_id
		 WHERE gg.genre_id = gr.id AND g.status = 'published'
		   AND (g.content_type = 'full' OR g.content_type IS NULL OR g.content_type = '')) AS game_count,
		COALESCE((SELECT COALESCE(NULLIF(g.header_image_url, ''), NULLIF(g.cover_image_url, ''))
		 FROM game_genres gg JOIN games g ON g.id = gg.game_id
		 WHERE gg.genre_id = gr.id AND g.status = 'published'
		   AND (g.content_type = 'full' OR g.content_type IS NULL OR g.content_type = '')
		   AND COALESCE(NULLIF(g.header_image_url, ''), NULLIF(g.cover_image_url, '')) IS NOT NULL
		 ORDER BY g.is_featured DESC, g.rating_count DESC, g.rating_average DESC, g.id ASC LIMIT 1), '') AS cover_image_url,
		gr.created_at, gr.updated_at
		FROM genres gr ORDER BY gr.name ASC`
	if err := database.DB.Raw(query).Scan(&genres).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil genre"})
		return
	}
	if genres == nil {
		genres = []genreWithStats{}
	}

	c.JSON(http.StatusOK, gin.H{"data": genres})
}

type tagWithStats struct {
	ID            uint      `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	GameCount     int64     `json:"game_count"`
	CoverImageURL string    `json:"cover_image_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// GetTags menampilkan seluruh tag beserta jumlah game Full Game published.
func (h *GameHandler) GetTags(c *gin.Context) {
	var tags []tagWithStats
	query := `SELECT t.id, t.name, t.slug,
		(SELECT COUNT(*) FROM game_tags gt JOIN games g ON g.id = gt.game_id
		 WHERE gt.tag_id = t.id AND g.status = 'published'
		   AND (g.content_type = 'full' OR g.content_type IS NULL OR g.content_type = '')) AS game_count,
		COALESCE((SELECT COALESCE(NULLIF(g.header_image_url, ''), NULLIF(g.cover_image_url, ''))
		 FROM game_tags gt JOIN games g ON g.id = gt.game_id
		 WHERE gt.tag_id = t.id AND g.status = 'published'
		   AND (g.content_type = 'full' OR g.content_type IS NULL OR g.content_type = '')
		   AND COALESCE(NULLIF(g.header_image_url, ''), NULLIF(g.cover_image_url, '')) IS NOT NULL
		 ORDER BY g.is_featured DESC, g.rating_count DESC, g.rating_average DESC, g.id ASC LIMIT 1), '') AS cover_image_url,
		t.created_at, t.updated_at
		FROM tags t ORDER BY t.name ASC`
	if err := database.DB.Raw(query).Scan(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil tag"})
		return
	}
	if tags == nil {
		tags = []tagWithStats{}
	}

	c.JSON(http.StatusOK, gin.H{"data": tags})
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
		GameID:     game.ID,
		UserID:     userID,
		Rating:     input.Rating,
		ReviewText: input.ReviewText,
	}

	err := database.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "game_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"rating":      input.Rating,
			"review_text": input.ReviewText,
			"updated_at":  time.Now(),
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
			"rating_count":   result.Count,
		}).Error
}
