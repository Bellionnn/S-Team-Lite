package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ExploreHandler menyediakan endpoint publik untuk halaman eksplorasi toko.
type ExploreHandler struct{}

func NewExploreHandler() *ExploreHandler {
	return &ExploreHandler{}
}

func parsePagination(c *gin.Context, defaultLimit, maxLimit int) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultLimit)))
	if err != nil || limit < 1 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return page, limit, true
}

func totalPages(total int64, limit int) int {
	if total <= 0 || limit <= 0 {
		return 0
	}
	return int((total + int64(limit) - 1) / int64(limit))
}

// GetDemos menampilkan Demo published yang game utamanya masih Full Game published.
// GET /api/demos
func (h *ExploreHandler) GetDemos(c *gin.Context) {
	page, limit, _ := parsePagination(c, 12, 100)
	q := strings.TrimSpace(c.Query("q"))
	sortKey := strings.TrimSpace(c.DefaultQuery("sort", "release_date"))

	order := ""
	switch sortKey {
	case "release_date", "latest":
		order = "games.release_date IS NULL ASC, games.release_date DESC, games.name ASC"
	case "name":
		order = "games.name ASC"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter sort tidak valid"})
		return
	}

	base := database.DB.Model(&models.Game{}).
		Joins("JOIN games AS base_games ON base_games.id = games.base_game_id").
		Where("games.status = ? AND games.content_type = ?", "published", models.GameContentTypeDemo).
		Where("base_games.status = ?", "published").
		Where("(base_games.content_type = 'full' OR base_games.content_type IS NULL OR base_games.content_type = '')")

	if q != "" {
		search := "%" + q + "%"
		base = base.Where(
			"(games.name LIKE ? OR base_games.name LIKE ? OR games.developer LIKE ? OR games.publisher LIKE ?)",
			search, search, search, search,
		)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Distinct("games.id").Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghitung daftar Demo"})
		return
	}

	var demos []models.Game
	if err := base.Session(&gorm.Session{}).
		Select("games.*").
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Preload("Requirements").
		Preload("BaseGame").
		Order(order).
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&demos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar Demo"})
		return
	}
	if demos == nil {
		demos = []models.Game{}
	}
	attachGamePricing(demos, time.Now())

	c.JSON(http.StatusOK, gin.H{
		"data": demos,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages(total, limit),
		},
	})
}

// GetSimilarGames menampilkan rekomendasi game mirip berdasarkan genre, tag,
// developer, dan publisher. Game dasar harus Full Game published.
// GET /api/similar-games?game=slug
func (h *ExploreHandler) GetSimilarGames(c *gin.Context) {
	slug := strings.TrimSpace(c.Query("game"))
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter game wajib diisi"})
		return
	}
	page, limit, _ := parsePagination(c, 12, 48)
	sortKey := strings.TrimSpace(c.DefaultQuery("sort", "match"))
	switch sortKey {
	case "match", "rating", "name", "release_date", "price_asc", "price_desc":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter sort tidak valid"})
		return
	}

	var base models.Game
	if err := database.DB.
		Where("games.slug = ? AND games.status = ?", slug, "published").
		Where(fullGameContentTypeCondition).
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		First(&base).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil game"})
		return
	}

	baseGenres := make(map[uint]bool, len(base.Genres))
	for _, genre := range base.Genres {
		baseGenres[genre.ID] = true
	}
	baseTags := make(map[uint]bool, len(base.Tags))
	for _, tag := range base.Tags {
		baseTags[tag.ID] = true
	}
	baseDeveloper := strings.ToLower(strings.TrimSpace(base.Developer))
	basePublisher := strings.ToLower(strings.TrimSpace(base.Publisher))

	var all []models.Game
	if err := database.DB.
		Where("games.status = ? AND games.id <> ?", "published", base.ID).
		Where(fullGameContentTypeCondition).
		Preload("Genres").
		Preload("Tags").
		Preload("Media").
		Find(&all).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil kandidat game mirip"})
		return
	}
	attachGamePricing(all, time.Now())

	type scoredGame struct {
		game  models.Game
		score int
	}
	scored := make([]scoredGame, 0, len(all))
	for _, game := range all {
		sharedGenres := 0
		for _, genre := range game.Genres {
			if baseGenres[genre.ID] {
				sharedGenres++
			}
		}
		sharedTags := 0
		for _, tag := range game.Tags {
			if baseTags[tag.ID] {
				sharedTags++
			}
		}
		sameDeveloper := baseDeveloper != "" && strings.ToLower(strings.TrimSpace(game.Developer)) == baseDeveloper
		samePublisher := basePublisher != "" && strings.ToLower(strings.TrimSpace(game.Publisher)) == basePublisher
		score := sharedGenres*10 + sharedTags*4
		if sameDeveloper {
			score += 2
		}
		if samePublisher {
			score += 2
		}
		if score <= 0 {
			continue
		}
		scored = append(scored, scoredGame{game: game, score: score})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		a, b := scored[i], scored[j]
		if sortKey == "match" {
			if a.score != b.score {
				return a.score > b.score
			}
		} else if sortKey == "rating" {
			if a.game.RatingAverage != b.game.RatingAverage {
				return a.game.RatingAverage > b.game.RatingAverage
			}
			if a.game.RatingCount != b.game.RatingCount {
				return a.game.RatingCount > b.game.RatingCount
			}
		} else if sortKey == "name" {
			return strings.ToLower(a.game.Name) < strings.ToLower(b.game.Name)
		} else if sortKey == "release_date" {
			if a.game.ReleaseDate == nil && b.game.ReleaseDate != nil {
				return false
			}
			if a.game.ReleaseDate != nil && b.game.ReleaseDate == nil {
				return true
			}
			if a.game.ReleaseDate != nil && b.game.ReleaseDate != nil && !a.game.ReleaseDate.Equal(*b.game.ReleaseDate) {
				return a.game.ReleaseDate.After(*b.game.ReleaseDate)
			}
		} else if sortKey == "price_asc" && a.game.EffectivePrice != b.game.EffectivePrice {
			return a.game.EffectivePrice < b.game.EffectivePrice
		} else if sortKey == "price_desc" && a.game.EffectivePrice != b.game.EffectivePrice {
			return a.game.EffectivePrice > b.game.EffectivePrice
		}
		if a.score != b.score {
			return a.score > b.score
		}
		if a.game.RatingAverage != b.game.RatingAverage {
			return a.game.RatingAverage > b.game.RatingAverage
		}
		if a.game.RatingCount != b.game.RatingCount {
			return a.game.RatingCount > b.game.RatingCount
		}
		return strings.ToLower(a.game.Name) < strings.ToLower(b.game.Name)
	})

	total := int64(len(scored))
	start := (page - 1) * limit
	if start > len(scored) {
		start = len(scored)
	}
	end := start + limit
	if end > len(scored) {
		end = len(scored)
	}
	data := make([]models.Game, 0, end-start)
	for _, item := range scored[start:end] {
		data = append(data, item.game)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       data,
		"base_game":  base,
		"pagination": gin.H{"page": page, "limit": limit, "total": total, "total_pages": totalPages(total, limit)},
	})
}

// GetStudios menampilkan daftar developer atau publisher yang memiliki game
// Full Game published. Dapat dipakai untuk halaman Developer dan Franchise.
// GET /api/studios?role=developer|publisher&min_games=1&q=&sort=&page=&limit=
func (h *ExploreHandler) GetStudios(c *gin.Context) {
	page, limit, _ := parsePagination(c, 24, 100)
	role := strings.ToLower(strings.TrimSpace(c.DefaultQuery("role", "developer")))
	column := "developer"
	if role == "publisher" {
		column = "publisher"
	} else if role != "developer" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter role harus developer atau publisher"})
		return
	}
	minGames, err := strconv.Atoi(c.DefaultQuery("min_games", "1"))
	if err != nil || minGames < 1 {
		minGames = 1
	}
	sortKey := strings.TrimSpace(c.DefaultQuery("sort", "games"))
	orderBy := ""
	switch sortKey {
	case "games":
		orderBy = "game_count DESC, name ASC"
	case "name":
		orderBy = "name ASC"
	case "rating":
		orderBy = "avg_rating DESC, game_count DESC, name ASC"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter sort tidak valid"})
		return
	}

	q := strings.TrimSpace(c.Query("q"))
	where := "g1.status = 'published' AND (g1.content_type = 'full' OR g1.content_type IS NULL OR g1.content_type = '') AND TRIM(COALESCE(g1." + column + ", '')) <> ''"
	params := make([]interface{}, 0, 2)
	if q != "" {
		where += " AND TRIM(g1." + column + ") LIKE ?"
		params = append(params, "%"+q+"%")
	}
	groupSQL := `SELECT TRIM(g1.` + column + `) AS name, COUNT(*) AS game_count, AVG(g1.rating_average) AS avg_rating,
		COALESCE((
			SELECT COALESCE(NULLIF(g2.header_image_url, ''), NULLIF(g2.cover_image_url, ''))
			FROM games g2
			WHERE g2.status = 'published'
			  AND (g2.content_type = 'full' OR g2.content_type IS NULL OR g2.content_type = '')
			  AND TRIM(g2.` + column + `) = TRIM(g1.` + column + `)
			  AND COALESCE(NULLIF(g2.header_image_url, ''), NULLIF(g2.cover_image_url, '')) IS NOT NULL
			ORDER BY g2.is_featured DESC, g2.rating_count DESC, g2.rating_average DESC, g2.id ASC
			LIMIT 1
		), '') AS cover_image_url
		FROM games g1
		WHERE ` + where + `
		GROUP BY g1.` + column + `
		HAVING COUNT(*) >= ?`

	type studioRow struct {
		Name          string  `json:"name"`
		GameCount     int64   `json:"game_count"`
		AvgRating     float64 `json:"avg_rating"`
		CoverImageURL string  `json:"cover_image_url"`
	}

	var total int64
	countParams := append(append([]interface{}{}, params...), minGames)
	if err := database.DB.Raw("SELECT COUNT(*) FROM ("+groupSQL+") AS grouped", countParams...).Scan(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghitung daftar studio"})
		return
	}

	listParams := append(append([]interface{}{}, countParams...), limit, (page-1)*limit)
	var rows []studioRow
	if err := database.DB.Raw(groupSQL+" ORDER BY "+orderBy+" LIMIT ? OFFSET ?", listParams...).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar studio"})
		return
	}
	if rows == nil {
		rows = []studioRow{}
	}

	type studioResponse struct {
		Name          string  `json:"name"`
		Role          string  `json:"role"`
		GameCount     int64   `json:"game_count"`
		AvgRating     float64 `json:"avg_rating"`
		CoverImageURL string  `json:"cover_image_url"`
	}
	data := make([]studioResponse, 0, len(rows))
	for _, row := range rows {
		data = append(data, studioResponse{
			Name:          row.Name,
			Role:          role,
			GameCount:     row.GameCount,
			AvgRating:     row.AvgRating,
			CoverImageURL: row.CoverImageURL,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       data,
		"pagination": gin.H{"page": page, "limit": limit, "total": total, "total_pages": totalPages(total, limit)},
	})
}

// GetCommunityReviews menampilkan review komunitas untuk game Full Game published.
// GET /api/community/reviews?sort=newest|highest|lowest&rating=&page=&limit=
func (h *ExploreHandler) GetCommunityReviews(c *gin.Context) {
	page, limit, _ := parsePagination(c, 10, 50)
	sortKey := strings.TrimSpace(c.DefaultQuery("sort", "newest"))
	orderBy := ""
	switch sortKey {
	case "newest":
		orderBy = "game_reviews.created_at DESC, game_reviews.id DESC"
	case "highest":
		orderBy = "game_reviews.rating DESC, game_reviews.created_at DESC, game_reviews.id DESC"
	case "lowest":
		orderBy = "game_reviews.rating ASC, game_reviews.created_at DESC, game_reviews.id DESC"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter sort tidak valid"})
		return
	}

	ratingFilter := 0
	if raw := strings.TrimSpace(c.Query("rating")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 5 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter rating harus 1 sampai 5"})
			return
		}
		ratingFilter = value
	}

	base := database.DB.Model(&models.GameReview{}).
		Joins("JOIN games ON games.id = game_reviews.game_id").
		Where("games.status = ?", "published").
		Where("(games.content_type = 'full' OR games.content_type IS NULL OR games.content_type = '')")
	if ratingFilter > 0 {
		base = base.Where("game_reviews.rating = ?", ratingFilter)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghitung review komunitas"})
		return
	}

	var reviews []models.GameReview
	if err := base.Session(&gorm.Session{}).
		Preload("User").
		Order(orderBy).
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&reviews).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil review komunitas"})
		return
	}
	if len(reviews) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"data":       []interface{}{},
			"pagination": gin.H{"page": page, "limit": limit, "total": total, "total_pages": totalPages(total, limit)},
			"summary":    gin.H{"total_reviews": 0, "average_rating": 0},
		})
		return
	}

	gameIDs := make([]uint, 0, len(reviews))
	for _, review := range reviews {
		gameIDs = append(gameIDs, review.GameID)
	}
	var games []models.Game
	if err := database.DB.Preload("Tags").Preload("Genres").Where("id IN ?", gameIDs).Find(&games).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data game review"})
		return
	}
	attachGamePricing(games, time.Now())
	gameByID := make(map[uint]models.Game, len(games))
	for _, game := range games {
		gameByID[game.ID] = game
	}

	type reviewUser struct {
		ID          uint   `json:"id"`
		Name        string `json:"name"`
		DisplayName string `json:"display_name"`
		Avatar      string `json:"avatar"`
	}
	type reviewGame struct {
		ID             uint         `json:"id"`
		Name           string       `json:"name"`
		Slug           string       `json:"slug"`
		CoverImageURL  string       `json:"cover_image_url"`
		HeaderImageURL string       `json:"header_image_url"`
		ContentType    string       `json:"content_type"`
		Developer      string       `json:"developer"`
		ReleaseDate    *time.Time   `json:"release_date"`
		IsFree         bool         `json:"is_free"`
		Price          uint64       `json:"price"`
		DiscountPrice  uint64       `json:"discount_price"`
		EffectivePrice uint64       `json:"effective_price"`
		BasePrice      uint64       `json:"base_price"`
		Tags           []models.Tag `json:"tags,omitempty"`
		Genres         []models.Genre `json:"genres,omitempty"`
	}
	type reviewItem struct {
		ID         uint       `json:"id"`
		GameID     uint       `json:"game_id"`
		Rating     uint8      `json:"rating"`
		ReviewText string     `json:"review_text"`
		CreatedAt  time.Time  `json:"created_at"`
		UpdatedAt  time.Time  `json:"updated_at"`
		User       reviewUser `json:"user"`
		Game       *reviewGame `json:"game,omitempty"`
	}
	data := make([]reviewItem, 0, len(reviews))
	for _, review := range reviews {
		item := reviewItem{
			ID:         review.ID,
			GameID:     review.GameID,
			Rating:     review.Rating,
			ReviewText: review.ReviewText,
			CreatedAt:  review.CreatedAt,
			UpdatedAt:  review.UpdatedAt,
			User: reviewUser{
				ID:          review.User.ID,
				Name:        review.User.Name,
				DisplayName: review.User.DisplayName,
				Avatar:      review.User.Avatar,
			},
		}
		if game, ok := gameByID[review.GameID]; ok {
			item.Game = &reviewGame{
				ID:             game.ID,
				Name:           game.Name,
				Slug:           game.Slug,
				CoverImageURL:  game.CoverImageURL,
				HeaderImageURL: game.HeaderImageURL,
				ContentType:    game.ContentType,
				Developer:      game.Developer,
				ReleaseDate:    game.ReleaseDate,
				IsFree:         game.IsFree,
				Price:          game.Price,
				DiscountPrice:  game.DiscountPrice,
				EffectivePrice: game.EffectivePrice,
				BasePrice:      game.BasePrice,
				Tags:           game.Tags,
				Genres:         game.Genres,
			}
		}
		data = append(data, item)
	}

	// Ringkasan global review komunitas (tanpa filter rating).
	var summaryRow struct {
		Total   int64   `json:"total_reviews"`
		Average float64 `json:"average_rating"`
	}
	database.DB.Model(&models.GameReview{}).
		Select("COUNT(*) AS total, COALESCE(AVG(game_reviews.rating), 0) AS average").
		Joins("JOIN games ON games.id = game_reviews.game_id").
		Where("games.status = ?", "published").
		Where("(games.content_type = 'full' OR games.content_type IS NULL OR games.content_type = '')").
		Scan(&summaryRow)

	c.JSON(http.StatusOK, gin.H{
		"data":       data,
		"pagination": gin.H{"page": page, "limit": limit, "total": total, "total_pages": totalPages(total, limit)},
		"summary":    gin.H{"total_reviews": summaryRow.Total, "average_rating": summaryRow.Average},
	})
}
