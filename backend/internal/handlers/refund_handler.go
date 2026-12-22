package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Enam status transaksi resmi (Stage I). Frontend bukan sumber kebenaran:
// perubahan status hanya melalui transisi backend yang tervalidasi di sini.
const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusCancelled = "cancelled"
	StatusFailed    = "failed"
	StatusRefunded  = "refunded"
	StatusExpired   = "expired"
)

// validTransactionTransition adalah satu-satunya peta transisi yang sah.
// refunded hanya dapat dicapai dari paid melalui penyelesaian refund
// (CompleteRefundRequest), expired hanya dari pending oleh sistem.
var validTransitions = map[string][]string{
	StatusPending:   {StatusPaid, StatusCancelled, StatusFailed, StatusExpired},
	StatusPaid:      {StatusRefunded},
	StatusCancelled: {},
	StatusFailed:    {},
	StatusRefunded:  {},
	StatusExpired:   {},
}

func validTransactionTransition(from, to string) bool {
	for _, allowed := range validTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

func isKnownTransactionStatus(status string) bool {
	_, ok := validTransitions[status]
	return ok
}

// recordStatusHistory mencatat perubahan status dalam transaksi DB yang sama.
func recordStatusHistory(tx *gorm.DB, transactionID uint, from, to, source string, actorUserID uint, note string) error {
	return tx.Create(&models.GameTransactionStatusHistory{
		GameTransactionID: transactionID,
		FromStatus:        from,
		ToStatus:          to,
		Source:            source,
		Note:              note,
		ActorUserID:       actorUserID,
	}).Error
}

// transitionTransactionStatus memvalidasi transisi, memperbarui status, dan
// mencatat histori secara atomik pada tx yang diberikan.
func transitionTransactionStatus(tx *gorm.DB, order *models.GameTransaction, to, source string, actorUserID uint, note string) error {
	from := order.Status
	if from == to {
		return nil
	}
	if !validTransactionTransition(from, to) {
		return fmt.Errorf("transisi status %s ke %s tidak diizinkan", from, to)
	}
	if err := tx.Model(&models.GameTransaction{}).
		Where("id = ? AND status = ?", order.ID, from).
		Update("status", to).Error; err != nil {
		return err
	}
	order.Status = to
	return recordStatusHistory(tx, order.ID, from, to, source, actorUserID, note)
}

// Kebijakan refund mengikuti standar Steam dan dapat dikonfigurasikan
// lewat environment: REFUND_WINDOW_DAYS (default 14),
// REFUND_MAX_PLAYTIME_MINUTES (default 120).
func refundPolicy() (windowDays int, maxPlaytimeMinutes int) {
	windowDays = 14
	maxPlaytimeMinutes = 120
	if v := strings.TrimSpace(os.Getenv("REFUND_WINDOW_DAYS")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			windowDays = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("REFUND_MAX_PLAYTIME_MINUTES")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			maxPlaytimeMinutes = parsed
		}
	}
	return windowDays, maxPlaytimeMinutes
}

// evaluateRefundEligibility memeriksa kelayakan berdasarkan data yang
// benar-benar tersedia. Sistem saat ini tidak memiliki pelacakan playtime
// tepercaya, sehingga playtime nil menghasilkan Unverified â€” bukan 0 jam
// dan bukan klaim otomatis < 2 jam.
func evaluateRefundEligibility(purchaseAt, now time.Time, playtimeMinutes *int, windowDays, maxPlaytimeMinutes int) (result string, notes string) {
	withinWindow := now.Sub(purchaseAt) <= time.Duration(windowDays)*24*time.Hour
	switch {
	case !withinWindow:
		return "manual_review", "Pengajuan berada di luar jendela standar " +
			strconv.Itoa(windowDays) + " hari sejak pembelian; memerlukan peninjauan khusus."
	case playtimeMinutes == nil:
		return "unverified", "Berada dalam jendela " + strconv.Itoa(windowDays) +
			" hari, tetapi waktu bermain belum dapat diverifikasi oleh sistem."
	case *playtimeMinutes < maxPlaytimeMinutes:
		return "eligible", "Memenuhi ketentuan standar (<= " + strconv.Itoa(windowDays) +
			" hari dan waktu bermain di bawah " + strconv.Itoa(maxPlaytimeMinutes) + " menit)."
	default:
		return "ineligible", "Waktu bermain terverifikasi telah mencapai atau melampaui " +
			strconv.Itoa(maxPlaytimeMinutes) + " menit; tidak memenuhi ketentuan standar."
	}
}

type RefundHandler struct{}

func NewRefundHandler() *RefundHandler {
	return &RefundHandler{}
}

var activeRefundStatuses = []string{"submitted", "under_review", "approved", "processing"}

// CreateRefundRequest mengajukan refund satu item game dari transaksi paid
// milik pengguna sendiri. Pengajuan tidak mengubah status transaksi.
func (h *RefundHandler) CreateRefundRequest(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var input struct {
		GameID     *uint  `json:"game_id"`
		ItemID     *uint  `json:"item_id"`
		ReasonCode string `json:"reason_code"`
		ReasonText string `json:"reason_text"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Format pengajuan refund tidak valid"})
		return
	}
	input.ReasonCode = strings.TrimSpace(input.ReasonCode)
	input.ReasonText = strings.TrimSpace(input.ReasonText)
	if len([]rune(input.ReasonText)) > 2000 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Alasan refund maksimal 2000 karakter"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai pengajuan refund"})
		return
	}
	defer tx.Rollback()

	var order models.GameTransaction
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").
		Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi tidak ditemukan"})
		return
	}
	if order.Status != StatusPaid {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Refund hanya dapat diajukan untuk transaksi berstatus paid"})
		return
	}

	var item *models.GameTransactionItem
	for i := range order.Items {
		candidate := &order.Items[i]
		if input.ItemID != nil && candidate.ID == *input.ItemID {
			item = candidate
			break
		}
		if input.GameID != nil && candidate.GameID == *input.GameID {
			item = candidate
			break
		}
	}
	if item == nil {
		if input.ItemID == nil && input.GameID == nil && len(order.Items) == 1 {
			item = &order.Items[0]
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Pilih game yang akan diajukan refund"})
			return
		}
	}
	allocations, err := loadVoucherAllocation(tx, order.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa alokasi voucher"})
		return
	}
	netItemAmount := voucherNetItemAmount(item.Subtotal, allocations, item.ID)
	if netItemAmount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Game gratis tidak memiliki nominal yang dapat direfund"})
		return
	}

	var completedSum uint64
	if err := tx.Model(&models.RefundRequest{}).
		Where("game_transaction_item_id = ? AND status = ?", item.ID, "completed").
		Select("COALESCE(SUM(refund_amount), 0)").Scan(&completedSum).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa riwayat refund"})
		return
	}
	if completedSum >= netItemAmount {
		c.JSON(http.StatusConflict, gin.H{"message": "Item game ini sudah pernah direfund"})
		return
	}

	var activeCount int64
	if err := tx.Model(&models.RefundRequest{}).
		Where("game_transaction_item_id = ? AND status IN ?", item.ID, activeRefundStatuses).
		Count(&activeCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa pengajuan refund aktif"})
		return
	}
	if activeCount > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Pengajuan refund untuk game ini sedang diproses"})
		return
	}

	windowDays, maxPlaytimeMinutes := refundPolicy()
	eligibility, notes := evaluateRefundEligibility(order.CreatedAt, time.Now(), nil, windowDays, maxPlaytimeMinutes)

	req := models.RefundRequest{
		UserID:                userID,
		GameTransactionID:     order.ID,
		GameTransactionItemID: item.ID,
		GameID:                item.GameID,
		GameName:              item.GameName,
		InvoiceNumber:         order.InvoiceNumber,
		Status:                "submitted",
		Eligibility:           eligibility,
		EligibilityNotes:      notes,
		ReasonCode:            input.ReasonCode,
		ReasonText:            input.ReasonText,
		RefundAmount:          netItemAmount - completedSum,
		PaymentMethod:         order.PaymentMethod,
	}
	if err := tx.Create(&req).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan pengajuan refund"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Pengajuan refund gagal disimpan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Pengajuan refund diterima untuk ditinjau", "data": req})
}

// ListMyRefundRequests menampilkan pengajuan refund milik pengguna untuk
// satu transaksinya sendiri.
func (h *RefundHandler) ListMyRefundRequests(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var count int64
	database.DB.Model(&models.GameTransaction{}).Where("id = ? AND user_id = ?", orderID, userID).Count(&count)
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi tidak ditemukan"})
		return
	}

	var requests []models.RefundRequest
	if err := database.DB.Where("game_transaction_id = ? AND user_id = ?", orderID, userID).
		Order("created_at DESC").Find(&requests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil pengajuan refund"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": requests})
}

// AdminListRefundRequests dengan filter status pengajuan, status transaksi,
// dan pencarian invoice/user/game.
func (h *RefundHandler) AdminListRefundRequests(c *gin.Context) {
	query := database.DB.Model(&models.RefundRequest{}).
		Preload("User").
		Preload("Transaction").
		Joins("JOIN game_transactions tx ON tx.id = refund_requests.game_transaction_id").
		Order("refund_requests.created_at DESC").
		Limit(200)

	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("refund_requests.status = ?", status)
	}
	if txStatus := strings.TrimSpace(c.Query("tx_status")); txStatus != "" {
		query = query.Where("tx.status = ?", txStatus)
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + q + "%"
		query = query.Joins("JOIN users u ON u.id = refund_requests.user_id").
			Where("refund_requests.invoice_number LIKE ? OR refund_requests.game_name LIKE ? OR u.name LIKE ? OR u.email LIKE ?",
				like, like, like, like)
	}

	var requests []models.RefundRequest
	if err := query.Find(&requests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil pengajuan refund"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": requests})
}

// AdminGetRefundRequest menampilkan detail pengajuan, transaksi terkait,
// dan histori status transaksi.
func (h *RefundHandler) AdminGetRefundRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID pengajuan refund tidak valid"})
		return
	}

	var req models.RefundRequest
	if err := database.DB.Preload("User").Preload("Transaction.Items").
		First(&req, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Pengajuan refund tidak ditemukan"})
		return
	}

	var history []models.GameTransactionStatusHistory
	database.DB.Where("game_transaction_id = ?", req.GameTransactionID).
		Order("created_at ASC").Find(&history)

	c.JSON(http.StatusOK, gin.H{"data": req, "status_history": history})
}

func loadRefundRequestForAction(c *gin.Context, tx *gorm.DB) (*models.RefundRequest, uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID pengajuan refund tidak valid"})
		return nil, 0, false
	}
	adminID := c.MustGet("userID").(uint)

	var req models.RefundRequest
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&req, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Pengajuan refund tidak ditemukan"})
		return nil, 0, false
	}
	return &req, adminID, true
}

func saveRefundStatus(c *gin.Context, tx *gorm.DB, req *models.RefundRequest, status string) bool {
	if err := tx.Model(req).Update("status", status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui pengajuan refund"})
		return false
	}
	req.Status = status
	return true
}

// AdminStartRefundReview memindahkan submitted -> under_review.
func (h *RefundHandler) AdminStartRefundReview(c *gin.Context) {
	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai peninjauan refund"})
		return
	}
	defer tx.Rollback()

	req, _, ok := loadRefundRequestForAction(c, tx)
	if !ok {
		return
	}
	if req.Status != "submitted" {
		c.JSON(http.StatusConflict, gin.H{"message": "Pengajuan refund tidak berada pada status submitted"})
		return
	}
	if !saveRefundStatus(c, tx, req, "under_review") {
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan perubahan refund"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Pengajuan refund mulai ditinjau", "data": req})
}

// AdminDecideRefundRequest menyetujui atau menolak. Keputusan ini TIDAK
// mengubah status pembayaran transaksi dan tidak berarti dana kembali.
func (h *RefundHandler) AdminDecideRefundRequest(c *gin.Context) {
	var input struct {
		Decision string `json:"decision" binding:"required"`
		Reason   string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Keputusan wajib diisi"})
		return
	}
	input.Decision = strings.ToLower(strings.TrimSpace(input.Decision))
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Decision != "approved" && input.Decision != "rejected" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Keputusan harus approved atau rejected"})
		return
	}
	if input.Decision == "rejected" && input.Reason == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Alasan penolakan wajib diisi"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai keputusan refund"})
		return
	}
	defer tx.Rollback()

	req, adminID, ok := loadRefundRequestForAction(c, tx)
	if !ok {
		return
	}
	if req.Status != "submitted" && req.Status != "under_review" {
		c.JSON(http.StatusConflict, gin.H{"message": "Pengajuan refund tidak dapat diputuskan dari status saat ini"})
		return
	}

	now := time.Now()
	req.DecidedBy = &adminID
	req.DecidedAt = &now
	req.DecisionReason = input.Reason
	req.Status = input.Decision
	if err := tx.Model(req).Updates(map[string]interface{}{
		"status":          req.Status,
		"decided_by":      req.DecidedBy,
		"decided_at":      req.DecidedAt,
		"decision_reason": req.DecisionReason,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan keputusan refund"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Keputusan refund gagal disimpan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Keputusan refund disimpan", "data": req})
}

// AdminProcessRefundRequest memindahkan approved -> processing. Pada tahap
// ini pengembalian dana dimulai tetapi belum terkonfirmasi selesai.
func (h *RefundHandler) AdminProcessRefundRequest(c *gin.Context) {
	var input struct {
		RefundMethod string `json:"refund_method"`
	}
	_ = c.ShouldBindJSON(&input)
	input.RefundMethod = strings.TrimSpace(input.RefundMethod)

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai proses refund"})
		return
	}
	defer tx.Rollback()

	req, _, ok := loadRefundRequestForAction(c, tx)
	if !ok {
		return
	}
	if req.Status != "approved" {
		c.JSON(http.StatusConflict, gin.H{"message": "Hanya pengajuan yang disetujui yang dapat diproses"})
		return
	}

	now := time.Now()
	req.ProcessedAt = &now
	if input.RefundMethod != "" {
		req.RefundMethod = input.RefundMethod
	} else if req.RefundMethod == "" {
		req.RefundMethod = req.PaymentMethod
	}
	req.Status = "processing"
	if err := tx.Model(req).Updates(map[string]interface{}{
		"status":        req.Status,
		"processed_at":  req.ProcessedAt,
		"refund_method": req.RefundMethod,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui proses refund"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Proses refund gagal disimpan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Proses pengembalian dana dimulai", "data": req})
}

// AdminCompleteRefundRequest menyelesaikan refund HANYA setelah admin
// mencatat referensi pengembalian dana yang sah dari mekanisme pembayaran
// yang digunakan toko (transfer manual terkonfirmasi saat ini). Dalam satu
// transaksi DB: pengajuan completed, refunded_amount bertambah, ownership
// game dicabut bila tidak ada kepemilikan paid lain, status tercatat, dan
// transaksi menjadi refunded hanya bila seluruh nominal telah direfund.
func (h *RefundHandler) AdminCompleteRefundRequest(c *gin.Context) {
	var input struct {
		Reference    string `json:"reference" binding:"required"`
		RefundMethod string `json:"refund_method"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Referensi pengembalian dana wajib diisi"})
		return
	}
	input.Reference = strings.TrimSpace(input.Reference)
	input.RefundMethod = strings.TrimSpace(input.RefundMethod)
	if input.Reference == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Referensi pengembalian dana wajib diisi"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai penyelesaian refund"})
		return
	}
	defer tx.Rollback()

	req, adminID, ok := loadRefundRequestForAction(c, tx)
	if !ok {
		return
	}
	if req.Status != "processing" {
		c.JSON(http.StatusConflict, gin.H{"message": "Hanya pengajuan berstatus processing yang dapat diselesaikan"})
		return
	}

	var order models.GameTransaction
	if err := tx.Preload("Items").Where("id = ?", req.GameTransactionID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi terkait tidak ditemukan"})
		return
	}
	if order.Status != StatusPaid {
		c.JSON(http.StatusConflict, gin.H{"message": "Transaksi terkait tidak lagi berstatus paid"})
		return
	}

	var item *models.GameTransactionItem
	for i := range order.Items {
		if order.Items[i].ID == req.GameTransactionItemID {
			item = &order.Items[i]
			break
		}
	}
	if item == nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Item game pada pengajuan refund tidak ditemukan"})
		return
	}

	var completedSum uint64
	if err := tx.Model(&models.RefundRequest{}).
		Where("game_transaction_item_id = ? AND status = ?", item.ID, "completed").
		Select("COALESCE(SUM(refund_amount), 0)").Scan(&completedSum).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa refund sebelumnya"})
		return
	}
	allocations, err := loadVoucherAllocation(tx, order.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa alokasi voucher"})
		return
	}
	netItemAmount := voucherNetItemAmount(item.Subtotal, allocations, item.ID)
	if completedSum+req.RefundAmount > netItemAmount {
		c.JSON(http.StatusConflict, gin.H{"message": "Nominal refund melebihi nominal item yang dapat dikembalikan"})
		return
	}

	now := time.Now()
	req.CompletedAt = &now
	req.ExternalReference = input.Reference
	if input.RefundMethod != "" {
		req.RefundMethod = input.RefundMethod
	}
	req.Status = "completed"
	if err := tx.Model(req).Updates(map[string]interface{}{
		"status":             req.Status,
		"completed_at":       req.CompletedAt,
		"external_reference": req.ExternalReference,
		"refund_method":      req.RefundMethod,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyelesaikan pengajuan refund"})
		return
	}

	newRefunded := order.RefundedAmount + req.RefundAmount
	if newRefunded > order.TotalAmount {
		newRefunded = order.TotalAmount
	}
	if err := tx.Model(&models.GameTransaction{}).Where("id = ?", order.ID).
		Update("refunded_amount", newRefunded).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat nominal refund pada transaksi"})
		return
	}
	order.RefundedAmount = newRefunded

	if newRefunded >= order.TotalAmount {
		if err := transitionTransactionStatus(tx, &order, StatusRefunded, "refund_completed", adminID, ""); err != nil {
			c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
			return
		}
	} else {
		if err := recordStatusHistory(tx, order.ID, StatusPaid, StatusPaid, "refund_item_completed", adminID, ""); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat riwayat refund"})
			return
		}
	}

	// Cabut ownership hanya bila tidak ada transaksi paid lain milik user
	// yang masih memiliki game yang sama tanpa refund completed.
	var otherOwned int64
	if err := tx.Model(&models.GameTransactionItem{}).
		Joins("JOIN game_transactions t ON t.id = game_transaction_items.game_transaction_id").
		Where("t.user_id = ? AND game_transaction_items.game_id = ? AND t.id <> ? AND t.status = ?",
			req.UserID, req.GameID, req.GameTransactionID, StatusPaid).
		Where("game_transaction_items.id NOT IN (SELECT game_transaction_item_id FROM refund_requests WHERE status = ? AND game_transaction_item_id = game_transaction_items.id)", "completed").
		Count(&otherOwned).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa kepemilikan game lain"})
		return
	}
	if otherOwned == 0 {
		if err := tx.Where("user_id = ? AND game_id = ?", req.UserID, req.GameID).
			Delete(&models.GameLibrary{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencabut kepemilikan game"})
			return
		}
	}

	// Clawback points earned from this transaction (proportional to refund amount)
	if err := clawbackPointsForRefund(tx, req, &order); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memproses clawback poin"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Penyelesaian refund gagal disimpan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Refund selesai dan tercatat", "data": req})
}
