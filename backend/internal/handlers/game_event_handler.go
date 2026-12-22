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
)

// GameEventHandler mengelola event game (publik + admin).
type GameEventHandler struct{}

func NewGameEventHandler() *GameEventHandler {
	return &GameEventHandler{}
}

var allowedEventStatuses = map[string]bool{
	"draft":     true,
	"published": true,
	"archived":  true,
}

// validateEventInput memvalidasi input pembuatan/pengeditan event.
func validateEventInput(title, slug, description, bannerImageURL, status string, startDate, endDate time.Time, sortOrder int) (string, int) {
	title = strings.TrimSpace(title)
	slug = strings.TrimSpace(slug)
	description = strings.TrimSpace(description)
	bannerImageURL = strings.TrimSpace(bannerImageURL)
	status = strings.TrimSpace(status)

	if title == "" {
		return "Judul event wajib diisi", http.StatusBadRequest
	}
	if slug == "" {
		return "Slug event wajib diisi", http.StatusBadRequest
	}
	if len(slug) > 220 {
		return "Slug terlalu panjang (maksimal 220 karakter)", http.StatusBadRequest
	}
	for _, char := range slug {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' || char == '_') {
			return "Slug hanya boleh mengandung huruf kecil, angka, strip, atau underscore", http.StatusBadRequest
		}
	}
	if !endDate.After(startDate) {
		return "Tanggal berakhir harus setelah tanggal mulai", http.StatusBadRequest
	}
	if status == "" {
		status = string(models.GameEventStatusDraft)
	}
	if !allowedEventStatuses[status] {
		return "Status tidak valid (draft, published, atau archived)", http.StatusBadRequest
	}
	return "", 0
}

// getEventByID mengambil event dengan preload games.
func getEventByID(id uint) (models.GameEvent, error) {
	var event models.GameEvent
	if err := database.DB.Preload("Games").First(&event, id).Error; err != nil {
		return models.GameEvent{}, err
	}
	return event, nil
}

// GetGameEventsPublic menampilkan daftar event aktif (published & periode aktif).
// GET /api/game-events
func (h *GameEventHandler) GetGameEventsPublic(c *gin.Context) {
	now := time.Now()
	var events []models.GameEvent
	if err := database.DB.Preload("Games", func(db *gorm.DB) *gorm.DB {
		return db.Where(fullGameContentTypeCondition)
	}).
		Where("status = ? AND start_date <= ? AND end_date >= ?",
			models.GameEventStatusPublished, now, now).
		Order("sort_order ASC, created_at DESC").
		Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar event"})
		return
	}
	if events == nil {
		events = []models.GameEvent{}
	}
	for i := range events {
		attachGamePricing(events[i].Games, now)
	}
	c.JSON(http.StatusOK, gin.H{"data": events})
}

// GetGameEventDetailPublic menampilkan detail satu event berdasarkan slug.
// GET /api/game-events/:slug
func (h *GameEventHandler) GetGameEventDetailPublic(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	now := time.Now()

	var event models.GameEvent
	if err := database.DB.Preload("Games", func(db *gorm.DB) *gorm.DB {
		return db.Where(fullGameContentTypeCondition)
	}).
		Where("slug = ? AND status = ? AND start_date <= ? AND end_date >= ?",
			slug, models.GameEventStatusPublished, now, now).First(&event).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan atau tidak aktif"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail event"})
		return
	}
	attachGamePricing(event.Games, now)
	c.JSON(http.StatusOK, gin.H{"data": event})
}

// AdminGetGameEvents menampilkan semua event untuk admin (termasuk draft/arsip).
// GET /api/admin/game-events
func (h *GameEventHandler) AdminGetGameEvents(c *gin.Context) {
	var events []models.GameEvent
	if err := database.DB.Preload("Games").Order("sort_order ASC, created_at DESC").Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar event"})
		return
	}
	if events == nil {
		events = []models.GameEvent{}
	}
	c.JSON(http.StatusOK, gin.H{"data": events})
}

// AdminGetGameEvent menampilkan detail event untuk admin.
// GET /api/admin/game-events/:id
func (h *GameEventHandler) AdminGetGameEvent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID event tidak valid"})
		return
	}
	event, err := getEventByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail event"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": event})
}

// AdminCreateGameEvent membuat event baru.
// POST /api/admin/game-events
func (h *GameEventHandler) AdminCreateGameEvent(c *gin.Context) {
	var input struct {
		Title          string    `json:"title" binding:"required"`
		Slug           string    `json:"slug" binding:"required"`
		Description    string    `json:"description"`
		BannerImageURL string    `json:"banner_image_url"`
		StartDate      time.Time `json:"start_date" binding:"required"`
		EndDate        time.Time `json:"end_date" binding:"required"`
		Status         string    `json:"status"`
		SortOrder      int       `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data event tidak valid"})
		return
	}

	if msg, status := validateEventInput(input.Title, input.Slug, input.Description, input.BannerImageURL, input.Status, input.StartDate, input.EndDate, input.SortOrder); msg != "" {
		c.JSON(status, gin.H{"message": msg})
		return
	}

	// Cek slug unik.
	var count int64
	database.DB.Model(&models.GameEvent{}).Where("slug = ?", input.Slug).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Slug event sudah digunakan"})
		return
	}

	event := models.GameEvent{
		Title:          input.Title,
		Slug:           input.Slug,
		Description:    input.Description,
		BannerImageURL: input.BannerImageURL,
		StartDate:      input.StartDate,
		EndDate:        input.EndDate,
		Status:         input.Status,
		SortOrder:      input.SortOrder,
	}
	if err := database.DB.Create(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat event"})
		return
	}
	database.DB.Preload("Games").First(&event, event.ID)
	c.JSON(http.StatusCreated, gin.H{"message": "Event berhasil dibuat", "data": event})
}

// AdminUpdateGameEvent memperbarui event.
// PUT /api/admin/game-events/:id
func (h *GameEventHandler) AdminUpdateGameEvent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID event tidak valid"})
		return
	}

	var event models.GameEvent
	if err := database.DB.First(&event, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil event"})
		return
	}

	var input struct {
		Title          string    `json:"title"`
		Slug           string    `json:"slug"`
		Description    string    `json:"description"`
		BannerImageURL string    `json:"banner_image_url"`
		StartDate      time.Time `json:"start_date"`
		EndDate        time.Time `json:"end_date"`
		Status         string    `json:"status"`
		SortOrder      int       `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data event tidak valid"})
		return
	}

	if msg, status := validateEventInput(input.Title, input.Slug, input.Description, input.BannerImageURL, input.Status, input.StartDate, input.EndDate, input.SortOrder); msg != "" {
		c.JSON(status, gin.H{"message": msg})
		return
	}

	// Cek slug unik kecuali event itu sendiri.
	var count int64
	database.DB.Model(&models.GameEvent{}).Where("slug = ? AND id <> ?", input.Slug, id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Slug event sudah digunakan"})
		return
	}

	updates := map[string]interface{}{
		"title":            input.Title,
		"slug":             input.Slug,
		"description":      input.Description,
		"banner_image_url": input.BannerImageURL,
		"start_date":       input.StartDate,
		"end_date":         input.EndDate,
		"status":           input.Status,
		"sort_order":       input.SortOrder,
	}
	if err := database.DB.Model(&event).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui event"})
		return
	}
	event, _ = getEventByID(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "Event berhasil diperbarui", "data": event})
}

// AdminSetGameEventStatus mengubah status event (publish/draft/archive).
// PATCH /api/admin/game-events/:id/status
func (h *GameEventHandler) AdminSetGameEventStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID event tidak valid"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status wajib diisi"})
		return
	}
	input.Status = strings.TrimSpace(input.Status)
	if !allowedEventStatuses[input.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status tidak valid (draft, published, atau archived)"})
		return
	}

	var event models.GameEvent
	if err := database.DB.First(&event, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil event"})
		return
	}

	if err := database.DB.Model(&event).Update("status", input.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah status event"})
		return
	}
	event, _ = getEventByID(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "Status event berhasil diubah", "data": event})
}

// AdminDeleteGameEvent menghapus event.
// DELETE /api/admin/game-events/:id
func (h *GameEventHandler) AdminDeleteGameEvent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID event tidak valid"})
		return
	}

	var event models.GameEvent
	if err := database.DB.First(&event, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil event"})
		return
	}
	if err := database.DB.Delete(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus event"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Event berhasil dihapus"})
}

// AdminAddGameEventGame menambahkan game terkait ke event.
// POST /api/admin/game-events/:id/games
func (h *GameEventHandler) AdminAddGameEventGame(c *gin.Context) {
	eventID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || eventID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID event tidak valid"})
		return
	}
	var input struct {
		GameID uint `json:"game_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.GameID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Game ID wajib diisi"})
		return
	}

	// Verifikasi event & game ada.
	if _, err := getEventByID(uint(eventID)); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa event"})
		return
	}
	var game models.Game
	if err := database.DB.First(&game, input.GameID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa game"})
		return
	}

	// Cegah duplikasi relasi.
	var count int64
	database.DB.Table("game_event_games").Where("game_event_id = ? AND game_id = ?", eventID, input.GameID).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Game sudah terdaftar dalam event ini"})
		return
	}

	if err := database.DB.Table("game_event_games").Create(map[string]interface{}{
		"game_event_id": eventID,
		"game_id":       input.GameID,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke event"})
		return
	}
	event, _ := getEventByID(uint(eventID))
	c.JSON(http.StatusCreated, gin.H{"message": "Game berhasil ditambahkan ke event", "data": event})
}

// AdminRemoveGameEventGame menghapus game terkait dari event.
// DELETE /api/admin/game-events/:id/games/:game_id
func (h *GameEventHandler) AdminRemoveGameEventGame(c *gin.Context) {
	eventID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || eventID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID event tidak valid"})
		return
	}
	gameID, err := strconv.ParseUint(c.Param("game_id"), 10, 64)
	if err != nil || gameID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID game tidak valid"})
		return
	}

	if _, err := getEventByID(uint(eventID)); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Event tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa event"})
		return
	}

	result := database.DB.Table("game_event_games").
		Where("game_event_id = ? AND game_id = ?", eventID, gameID).Delete(&models.GameEventGame{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus game dari event"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak terdaftar dalam event ini"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil dihapus dari event"})
}
