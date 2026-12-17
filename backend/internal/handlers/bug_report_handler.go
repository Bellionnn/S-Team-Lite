package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// bugReportSubmitCooldown membatasi pengiriman laporan beruntun dari satu
// pengguna (in-memory, per instance backend) untuk mengurangi spam.
const bugReportSubmitCooldown = 10 * time.Second

type BugReportHandler struct {
	submitMu     sync.Mutex
	lastSubmitAt map[uint]time.Time
}

func NewBugReportHandler() *BugReportHandler {
	return &BugReportHandler{
		lastSubmitAt: make(map[uint]time.Time),
	}
}

const (
	bugReportTitleMaxLength       = 200
	bugReportDescriptionMaxLength = 5000
)

var validBugReportCategories = map[string]bool{
	models.BugReportCategoryUI:             true,
	models.BugReportCategoryAccount:        true,
	models.BugReportCategoryLibrary:        true,
	models.BugReportCategoryTransaction:    true,
	models.BugReportCategoryRewardsVoucher: true,
	models.BugReportCategoryGameDemo:       true,
	models.BugReportCategoryOther:          true,
}

var validBugReportStatuses = map[string]bool{
	models.BugReportStatusNew:        true,
	models.BugReportStatusInProgress: true,
	models.BugReportStatusResolved:   true,
	models.BugReportStatusRejected:   true,
}

func isValidBugReportCategory(category string) bool {
	return validBugReportCategories[category]
}

func isValidBugReportStatus(status string) bool {
	return validBugReportStatuses[status]
}

// CreateBugReport menerima laporan bug dari pengguna terautentikasi.
// UserID selalu diambil dari JWT; field user_id/status dari body diabaikan.
// POST /api/bug-reports
func (h *BugReportHandler) CreateBugReport(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		Title       string `json:"title"`
		Category    string `json:"category"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Format laporan bug tidak valid"})
		return
	}

	title := strings.TrimSpace(input.Title)
	category := strings.ToLower(strings.TrimSpace(input.Category))
	description := strings.TrimSpace(input.Description)

	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Judul laporan wajib diisi"})
		return
	}
	if utf8.RuneCountInString(title) > bugReportTitleMaxLength {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Judul laporan maksimal 200 karakter"})
		return
	}
	if !isValidBugReportCategory(category) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Kategori laporan tidak valid"})
		return
	}
	if description == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Deskripsi laporan wajib diisi"})
		return
	}
	if utf8.RuneCountInString(description) > bugReportDescriptionMaxLength {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Deskripsi laporan maksimal 5000 karakter"})
		return
	}

	// Batasi pengiriman beruntun dari pengguna yang sama.
	h.submitMu.Lock()
	if h.lastSubmitAt == nil {
		h.lastSubmitAt = make(map[uint]time.Time)
	}
	if last, ok := h.lastSubmitAt[userID]; ok && time.Since(last) < bugReportSubmitCooldown {
		h.submitMu.Unlock()
		c.JSON(http.StatusTooManyRequests, gin.H{"message": "Terlalu banyak laporan dalam waktu singkat. Silakan coba lagi sebentar lagi."})
		return
	}
	h.lastSubmitAt[userID] = time.Now()
	h.submitMu.Unlock()

	report := models.BugReport{
		UserID:      userID,
		Title:       title,
		Category:    category,
		Description: description,
		Status:      models.BugReportStatusNew,
	}
	if err := database.DB.Create(&report).Error; err != nil {
		h.submitMu.Lock()
		delete(h.lastSubmitAt, userID)
		h.submitMu.Unlock()
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan laporan bug"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Laporan bug berhasil dikirim",
		"data":    report,
	})
}

// AdminListBugReports mengembalikan daftar laporan bug dengan pencarian
// judul/pelapor, filter kategori/status, dan pagination.
// GET /api/admin/bug-reports
func (h *BugReportHandler) AdminListBugReports(c *gin.Context) {
	page, err := strconv.Atoi(strings.TrimSpace(c.DefaultQuery("page", "1")))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(strings.TrimSpace(c.DefaultQuery("limit", "20")))
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	category := strings.ToLower(strings.TrimSpace(c.Query("category")))
	if category != "" && !isValidBugReportCategory(category) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Kategori filter tidak valid"})
		return
	}
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	if status != "" && !isValidBugReportStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status filter tidak valid"})
		return
	}
	q := strings.TrimSpace(c.Query("q"))

	buildQuery := func() *gorm.DB {
		query := database.DB.Model(&models.BugReport{})
		if q != "" {
			like := "%" + q + "%"
			query = query.Joins("JOIN users ON users.id = bug_reports.user_id").
				Where("(bug_reports.title LIKE ? OR users.name LIKE ? OR users.display_name LIKE ? OR users.email LIKE ?)", like, like, like, like)
		}
		if category != "" {
			query = query.Where("bug_reports.category = ?", category)
		}
		if status != "" {
			query = query.Where("bug_reports.status = ?", status)
		}
		return query
	}

	var total int64
	if err := buildQuery().Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar laporan bug"})
		return
	}

	var reports []models.BugReport
	if err := buildQuery().
		Select("bug_reports.*").
		Preload("User").
		Order("bug_reports.created_at DESC, bug_reports.id DESC").
		Limit(limit).
		Offset((page - 1) * limit).
		Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar laporan bug"})
		return
	}

	var totalPages int64
	if total > 0 {
		totalPages = (total + int64(limit) - 1) / int64(limit)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": reports,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// AdminGetBugReport mengembalikan detail satu laporan bug beserta pelapor.
// GET /api/admin/bug-reports/:id
func (h *BugReportHandler) AdminGetBugReport(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID laporan bug tidak valid"})
		return
	}

	var report models.BugReport
	if err := database.DB.Preload("User").First(&report, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Laporan bug tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil detail laporan bug"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": report})
}

// AdminUpdateBugReportStatus memperbarui status tindak lanjut laporan bug.
// Identitas pelapor dan isi laporan tidak dapat diubah lewat endpoint ini.
// PATCH /api/admin/bug-reports/:id/status
func (h *BugReportHandler) AdminUpdateBugReportStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID laporan bug tidak valid"})
		return
	}

	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status laporan wajib diisi"})
		return
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if !isValidBugReportStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status laporan tidak valid"})
		return
	}

	var report models.BugReport
	if err := database.DB.First(&report, uint(id)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Laporan bug tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil laporan bug"})
		return
	}
	if err := database.DB.Model(&report).Update("status", status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui status laporan bug"})
		return
	}

	var updated models.BugReport
	if err := database.DB.Preload("User").First(&updated, report.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil laporan bug terbaru"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status laporan bug berhasil diperbarui",
		"data":    updated,
	})
}
