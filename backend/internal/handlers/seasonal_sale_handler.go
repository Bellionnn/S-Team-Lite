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

// SeasonalSaleHandler mengelola promosi seasonal sales (publik + admin).
type SeasonalSaleHandler struct{}

func NewSeasonalSaleHandler() *SeasonalSaleHandler {
	return &SeasonalSaleHandler{}
}

var allowedSaleStatuses = map[string]bool{
	"draft":     true,
	"published": true,
	"archived":  true,
}

var allowedSaleDiscountTypes = map[string]bool{
	"percentage": true,
	"fixed":      true,
}

// validateSaleInput memvalidasi input promosi seasonal sale.
func validateSaleInput(name, slug, discountType string, discountValue, maxDiscountAmount uint64, startsAt, endsAt time.Time, status string) (string, int) {
	name = strings.TrimSpace(name)
	slug = strings.TrimSpace(slug)
	discountType = strings.TrimSpace(discountType)
	discountType = strings.ToLower(discountType)
	status = strings.TrimSpace(status)

	if name == "" {
		return "Nama promosi wajib diisi", http.StatusBadRequest
	}
	if slug == "" {
		return "Slug promosi wajib diisi", http.StatusBadRequest
	}
	if len(slug) > 220 {
		return "Slug terlalu panjang (maksimal 220 karakter)", http.StatusBadRequest
	}
	for _, char := range slug {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' || char == '_') {
			return "Slug hanya boleh mengandung huruf kecil, angka, strip, atau underscore", http.StatusBadRequest
		}
	}
	if !endsAt.After(startsAt) {
		return "Tanggal berakhir harus setelah tanggal mulai", http.StatusBadRequest
	}
	if status == "" {
		status = string(models.SeasonalSaleStatusDraft)
	}
	if !allowedSaleStatuses[status] {
		return "Status tidak valid (draft, published, atau archived)", http.StatusBadRequest
	}
	if !allowedSaleDiscountTypes[discountType] {
		return "Tipe diskon tidak valid (percentage atau fixed)", http.StatusBadRequest
	}
	switch discountType {
	case "percentage":
		if discountValue == 0 || discountValue > 100 {
			return "Persentase diskon harus antara 1 sampai 100", http.StatusBadRequest
		}
	case "fixed":
		if discountValue == 0 {
			return "Nilai diskon fixed harus lebih besar dari 0", http.StatusBadRequest
		}
	}
	return "", 0
}

func getSaleByID(id uint) (models.SeasonalSale, error) {
	var sale models.SeasonalSale
	if err := database.DB.Preload("Games").First(&sale, id).Error; err != nil {
		return models.SeasonalSale{}, err
	}
	attachGamePricing(sale.Games, time.Now())
	return sale, nil
}

// attachSalesPricing memastikan setiap game pada daftar promosi memakai
// perhitungan harga backend yang sama dengan katalog dan checkout.
func attachSalesPricing(sales []models.SeasonalSale, now time.Time) {
	for i := range sales {
		attachGamePricing(sales[i].Games, now)
	}
}

// GetSeasonalSalesPublic menampilkan daftar promosi aktif.
// GET /api/seasonal-sales
func (h *SeasonalSaleHandler) GetSeasonalSalesPublic(c *gin.Context) {
	now := time.Now()
	var sales []models.SeasonalSale
	if err := database.DB.Preload("Games", func(db *gorm.DB) *gorm.DB {
		return db.Where("games.status = ?", "published").Where(fullGameContentTypeCondition)
	}).
		Where("status = ? AND starts_at <= ? AND ends_at >= ?",
			models.SeasonalSaleStatusPublished, now, now).
		Order("sort_order ASC, created_at DESC").
		Find(&sales).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar promosi"})
		return
	}
	if sales == nil {
		sales = []models.SeasonalSale{}
	}
	attachSalesPricing(sales, now)
	c.JSON(http.StatusOK, gin.H{"data": sales})
}

// GetSeasonalSaleDetailPublic menampilkan detail promosi berdasarkan slug.
// GET /api/seasonal-sales/:slug
func (h *SeasonalSaleHandler) GetSeasonalSaleDetailPublic(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	now := time.Now()

	var sale models.SeasonalSale
	if err := database.DB.Preload("Games", func(db *gorm.DB) *gorm.DB {
		return db.Where("games.status = ?", "published").Where(fullGameContentTypeCondition)
	}).
		Where("slug = ? AND status = ? AND starts_at <= ? AND ends_at >= ?",
			slug, models.SeasonalSaleStatusPublished, now, now).First(&sale).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan atau tidak aktif"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail promosi"})
		return
	}
	attachGamePricing(sale.Games, now)
	c.JSON(http.StatusOK, gin.H{"data": sale})
}

// AdminGetSeasonalSales menampilkan semua promosi untuk admin.
// GET /api/admin/seasonal-sales
func (h *SeasonalSaleHandler) AdminGetSeasonalSales(c *gin.Context) {
	var sales []models.SeasonalSale
	if err := database.DB.Preload("Games").Order("sort_order ASC, created_at DESC").Find(&sales).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar promosi"})
		return
	}
	if sales == nil {
		sales = []models.SeasonalSale{}
	}
	attachSalesPricing(sales, time.Now())
	c.JSON(http.StatusOK, gin.H{"data": sales})
}

// AdminGetSeasonalSale menampilkan detail promosi untuk admin.
// GET /api/admin/seasonal-sales/:id
func (h *SeasonalSaleHandler) AdminGetSeasonalSale(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID promosi tidak valid"})
		return
	}
	sale, err := getSaleByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail promosi"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": sale})
}

// AdminCreateSeasonalSale membuat promosi baru.
// POST /api/admin/seasonal-sales
func (h *SeasonalSaleHandler) AdminCreateSeasonalSale(c *gin.Context) {
	var input struct {
		Name              string    `json:"name" binding:"required"`
		Slug              string    `json:"slug" binding:"required"`
		Description       string    `json:"description"`
		BannerImageURL    string    `json:"banner_image_url"`
		StartsAt          time.Time `json:"starts_at" binding:"required"`
		EndsAt            time.Time `json:"ends_at" binding:"required"`
		Status            string    `json:"status"`
		DiscountType      string    `json:"discount_type" binding:"required"`
		DiscountValue     uint64    `json:"discount_value"`
		MaxDiscountAmount uint64    `json:"max_discount_amount"`
		SortOrder         int       `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data promosi tidak valid"})
		return
	}

	if msg, status := validateSaleInput(input.Name, input.Slug, input.DiscountType, input.DiscountValue, input.MaxDiscountAmount, input.StartsAt, input.EndsAt, input.Status); msg != "" {
		c.JSON(status, gin.H{"message": msg})
		return
	}

	var count int64
	database.DB.Model(&models.SeasonalSale{}).Where("slug = ?", input.Slug).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Slug promosi sudah digunakan"})
		return
	}

	sale := models.SeasonalSale{
		Name:              input.Name,
		Slug:              input.Slug,
		Description:       input.Description,
		BannerImageURL:    input.BannerImageURL,
		StartsAt:          input.StartsAt,
		EndsAt:            input.EndsAt,
		Status:            input.Status,
		DiscountType:      input.DiscountType,
		DiscountValue:     input.DiscountValue,
		MaxDiscountAmount: input.MaxDiscountAmount,
		SortOrder:         input.SortOrder,
	}
	if err := database.DB.Create(&sale).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat promosi"})
		return
	}
	if refreshed, err := getSaleByID(sale.ID); err == nil {
		sale = refreshed
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Promosi berhasil dibuat", "data": sale})
}

// AdminUpdateSeasonalSale memperbarui promosi.
// PUT /api/admin/seasonal-sales/:id
func (h *SeasonalSaleHandler) AdminUpdateSeasonalSale(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID promosi tidak valid"})
		return
	}

	var sale models.SeasonalSale
	if err := database.DB.First(&sale, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil promosi"})
		return
	}

	var input struct {
		Name              string    `json:"name"`
		Slug              string    `json:"slug"`
		Description       string    `json:"description"`
		BannerImageURL    string    `json:"banner_image_url"`
		StartsAt          time.Time `json:"starts_at"`
		EndsAt            time.Time `json:"ends_at"`
		Status            string    `json:"status"`
		DiscountType      string    `json:"discount_type"`
		DiscountValue     uint64    `json:"discount_value"`
		MaxDiscountAmount uint64    `json:"max_discount_amount"`
		SortOrder         int       `json:"sort_order"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data promosi tidak valid"})
		return
	}

	if msg, status := validateSaleInput(input.Name, input.Slug, input.DiscountType, input.DiscountValue, input.MaxDiscountAmount, input.StartsAt, input.EndsAt, input.Status); msg != "" {
		c.JSON(status, gin.H{"message": msg})
		return
	}

	var count int64
	database.DB.Model(&models.SeasonalSale{}).Where("slug = ? AND id <> ?", input.Slug, id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Slug promosi sudah digunakan"})
		return
	}

	updates := map[string]interface{}{
		"name":                input.Name,
		"slug":                input.Slug,
		"description":         input.Description,
		"banner_image_url":    input.BannerImageURL,
		"starts_at":           input.StartsAt,
		"ends_at":             input.EndsAt,
		"status":              input.Status,
		"discount_type":       input.DiscountType,
		"discount_value":      input.DiscountValue,
		"max_discount_amount": input.MaxDiscountAmount,
		"sort_order":          input.SortOrder,
	}
	if err := database.DB.Model(&sale).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui promosi"})
		return
	}
	sale, _ = getSaleByID(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "Promosi berhasil diperbarui", "data": sale})
}

// AdminSetSeasonalSaleStatus mengubah status promosi.
// PATCH /api/admin/seasonal-sales/:id/status
func (h *SeasonalSaleHandler) AdminSetSeasonalSaleStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID promosi tidak valid"})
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
	if !allowedSaleStatuses[input.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status tidak valid (draft, published, atau archived)"})
		return
	}

	var sale models.SeasonalSale
	if err := database.DB.First(&sale, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil promosi"})
		return
	}

	if err := database.DB.Model(&sale).Update("status", input.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah status promosi"})
		return
	}
	sale, _ = getSaleByID(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "Status promosi berhasil diubah", "data": sale})
}

// AdminDeleteSeasonalSale menghapus promosi.
// DELETE /api/admin/seasonal-sales/:id
func (h *SeasonalSaleHandler) AdminDeleteSeasonalSale(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID promosi tidak valid"})
		return
	}
	var sale models.SeasonalSale
	if err := database.DB.First(&sale, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil promosi"})
		return
	}
	if err := database.DB.Delete(&sale).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus promosi"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Promosi berhasil dihapus"})
}

// AdminAddSeasonalSaleGame menambahkan game ke promosi.
// POST /api/admin/seasonal-sales/:id/games
func (h *SeasonalSaleHandler) AdminAddSeasonalSaleGame(c *gin.Context) {
	saleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || saleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID promosi tidak valid"})
		return
	}
	var input struct {
		GameID uint `json:"game_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.GameID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Game ID wajib diisi"})
		return
	}

	if _, err := getSaleByID(uint(saleID)); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa promosi"})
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

	var count int64
	database.DB.Table("seasonal_sale_games").Where("seasonal_sale_id = ? AND game_id = ?", saleID, input.GameID).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Game sudah terdaftar dalam promosi ini"})
		return
	}

	if err := database.DB.Table("seasonal_sale_games").Create(map[string]interface{}{
		"seasonal_sale_id": saleID,
		"game_id":          input.GameID,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke promosi"})
		return
	}
	sale, _ := getSaleByID(uint(saleID))
	c.JSON(http.StatusCreated, gin.H{"message": "Game berhasil ditambahkan ke promosi", "data": sale})
}

// AdminRemoveSeasonalSaleGame menghapus game dari promosi.
// DELETE /api/admin/seasonal-sales/:id/games/:game_id
func (h *SeasonalSaleHandler) AdminRemoveSeasonalSaleGame(c *gin.Context) {
	saleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || saleID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID promosi tidak valid"})
		return
	}
	gameID, err := strconv.ParseUint(c.Param("game_id"), 10, 64)
	if err != nil || gameID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID game tidak valid"})
		return
	}

	if _, err := getSaleByID(uint(saleID)); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Promosi tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa promosi"})
		return
	}

	result := database.DB.Table("seasonal_sale_games").
		Where("seasonal_sale_id = ? AND game_id = ?", saleID, gameID).Delete(&models.SeasonalSaleGame{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus game dari promosi"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Game tidak terdaftar dalam promosi ini"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Game berhasil dihapus dari promosi"})
}
