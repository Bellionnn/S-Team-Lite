package handlers

import (
	"encoding/json"
	"errors"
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

type RewardHandler struct{}

func NewRewardHandler() *RewardHandler {
	return &RewardHandler{}
}

// Earning configuration - can be overridden by env
const (
	DefaultEarningRateNumerator   = 1     // 1 point
	DefaultEarningRateDenominator = 10000 // per Rp10,000
)

// earningConfig returns the earning rate from env or defaults
func earningConfig() (numerator, denominator int) {
	num := DefaultEarningRateNumerator
	den := DefaultEarningRateDenominator
	if v := strings.TrimSpace(os.Getenv("REWARD_EARNING_NUMERATOR")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			num = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("REWARD_EARNING_DENOMINATOR")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			den = parsed
		}
	}
	return num, den
}

// calculateEarnedPoints computes points from net paid amount using integer arithmetic
func calculateEarnedPoints(netAmount uint64) uint64 {
	num, den := earningConfig()
	if den == 0 {
		return 0
	}
	return (netAmount * uint64(num)) / uint64(den)
}

// normalizeRewardMetadata memvalidasi dan merapikan metadata reward sebelum
// disimpan. Voucher wajib memiliki konfigurasi diskon yang valid; badge boleh
// memakai metadata kosong tetapi bila diisi harus berupa objek JSON.
func normalizeRewardMetadata(rewardType, raw string) (string, string, int) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		if rewardType == models.RewardTypeVoucher {
			return "", "Metadata voucher wajib diisi", http.StatusBadRequest
		}
		return "", "", 0
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &object); err != nil || object == nil {
		return "", "Metadata harus berupa objek JSON yang valid", http.StatusBadRequest
	}

	if rewardType == models.RewardTypeVoucher {
		var config struct {
			DiscountType      string `json:"discount_type"`
			DiscountValue     uint64 `json:"discount_value"`
			MaxDiscountAmount uint64 `json:"max_discount_amount"`
			MinimumSpend      uint64 `json:"minimum_spend"`
			ValidityDays      int    `json:"validity_days"`
			UsageQuota        uint64 `json:"usage_quota"`
			PerUserLimit      uint64 `json:"per_user_limit"`
		}
		if err := json.Unmarshal([]byte(raw), &config); err != nil {
			return "", "Metadata voucher tidak valid", http.StatusBadRequest
		}
		discountType := strings.ToLower(strings.TrimSpace(config.DiscountType))
		if discountType != "nominal" && discountType != "percentage" {
			return "", "Tipe diskon voucher harus nominal atau percentage", http.StatusBadRequest
		}
		if config.DiscountValue == 0 {
			return "", "Nilai diskon voucher harus lebih dari 0", http.StatusBadRequest
		}
		if discountType == "percentage" && config.DiscountValue > 100 {
			return "", "Persentase diskon voucher maksimal 100", http.StatusBadRequest
		}
		if config.ValidityDays < 0 {
			return "", "Masa berlaku voucher tidak boleh negatif", http.StatusBadRequest
		}

		var normalized map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &normalized); err != nil {
			return "", "Metadata voucher tidak valid", http.StatusBadRequest
		}
		normalized["discount_type"] = discountType
		encoded, err := json.Marshal(normalized)
		if err != nil {
			return "", "Metadata voucher tidak valid", http.StatusBadRequest
		}
		return string(encoded), "", 0
	}

	if rewardType == models.RewardTypeBadge {
		var badge struct {
			Name     string `json:"name"`
			ImageURL string `json:"image_url"`
		}
		if err := json.Unmarshal([]byte(raw), &badge); err != nil {
			return "", "Metadata badge tidak valid", http.StatusBadRequest
		}
	}
	return raw, "", 0
}

// getOrCreatePointAccount returns the user's point account, creating if needed
func getOrCreatePointAccount(tx *gorm.DB, userID uint) (*models.RewardPointAccount, error) {
	var account models.RewardPointAccount
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ?", userID).
		First(&account).Error
	if err == nil {
		return &account, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	account = models.RewardPointAccount{
		UserID:  userID,
		Balance: 0,
	}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&account).Error; err != nil {
		return nil, err
	}
	// Baca ulang dengan lock agar akun yang baru dibuat atau baru dibuat
	// transaksi lain selalu mengembalikan saldo terbaru.
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ?", userID).
		First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// addLedgerEntry creates a ledger entry within the given transaction
func addLedgerEntry(tx *gorm.DB, userID uint, amount int64, ledgerType, refType string, refID uint, description string, balanceAfter uint64) error {
	return tx.Create(&models.RewardPointLedger{
		UserID:        userID,
		Amount:        amount,
		Type:          ledgerType,
		ReferenceType: refType,
		ReferenceID:   refID,
		Description:   description,
		BalanceAfter:  balanceAfter,
	}).Error
}

// earnPointsForTransaction awards points when a transaction becomes paid.
// Idempotent: uses unique constraint on (user_id, type, reference_type, reference_id)
// to prevent double earning for the same transaction.
func earnPointsForTransaction(tx *gorm.DB, transaction *models.GameTransaction) error {
	if transaction.Status != "paid" {
		return nil
	}
	if transaction.TotalAmount == 0 {
		return nil // zero-total transactions don't earn points by default
	}

	userID := transaction.UserID
	netAmount := transaction.TotalAmount // already net of voucher discount

	points := calculateEarnedPoints(netAmount)
	if points == 0 {
		return nil
	}

	account, err := getOrCreatePointAccount(tx, userID)
	if err != nil {
		return err
	}

	// Check if already earned for this transaction (idempotency)
	var existingCount int64
	if err := tx.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ? AND reference_type = ? AND reference_id = ?",
			userID, models.LedgerTypeEarnPurchase, "game_transaction", transaction.ID).
		Count(&existingCount).Error; err != nil {
		return err
	}
	if existingCount > 0 {
		return nil // already earned
	}

	newBalance := account.Balance + points
	account.Balance = newBalance
	account.LifetimeEarned += points
	if err := tx.Save(account).Error; err != nil {
		return err
	}

	return addLedgerEntry(tx, userID, int64(points), models.LedgerTypeEarnPurchase,
		"game_transaction", transaction.ID,
		fmt.Sprintf("Pembelian %s (netto Rp%d)", transaction.InvoiceNumber, netAmount),
		newBalance)
}

// clawbackPointsForRefund deducts points when a refund is completed.
// Proportional to cumulative refund amount vs original net paid amount.
// Uses cumulative calculation to avoid floor division loss across partial refunds.
// Idempotent per refund request (unique constraint on reference).
func clawbackPointsForRefund(tx *gorm.DB, refundReq *models.RefundRequest, order *models.GameTransaction) error {
	if refundReq.RefundAmount == 0 {
		return nil
	}
	if order.TotalAmount == 0 {
		return nil // nothing to clawback from zero-total
	}

	userID := refundReq.UserID
	// Total points originally earned from this transaction
	originalPoints := calculateEarnedPoints(order.TotalAmount)
	if originalPoints == 0 {
		return nil
	}

	// Check idempotency - unique constraint on reference
	var existingCount int64
	if err := tx.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ? AND reference_type = ? AND reference_id = ?",
			userID, models.LedgerTypeRefundClawback, "refund_request", refundReq.ID).
		Count(&existingCount).Error; err != nil {
		return err
	}
	if existingCount > 0 {
		return nil // already clawed back
	}

	// CUMULATIVE CLAWBACK CALCULATION
	// Total refunded amount for this transaction (includes current refund, updated before this call)
	totalRefunded := order.RefundedAmount
	if totalRefunded > order.TotalAmount {
		totalRefunded = order.TotalAmount
	}

	// Total clawback that should have happened based on cumulative refund
	// Using integer arithmetic: (totalRefunded * originalPoints) / order.TotalAmount
	totalClawback := (totalRefunded * originalPoints) / order.TotalAmount

	// Already clawed back from previous refunds (sum of ledger entries for this transaction)
	var alreadyClawedBack int64
	if err := tx.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ? AND reference_type = ? AND reference_id IN (SELECT id FROM refund_requests WHERE game_transaction_id = ?)",
			userID, models.LedgerTypeRefundClawback, "refund_request", order.ID).
		Select("COALESCE(SUM(ABS(amount)), 0)").
		Scan(&alreadyClawedBack).Error; err != nil {
		return err
	}

	// This refund's clawback = total needed - already done
	clawback := totalClawback - uint64(alreadyClawedBack)
	if clawback == 0 {
		return nil
	}

	account, err := getOrCreatePointAccount(tx, userID)
	if err != nil {
		return err
	}

	// Deduct points, but not below zero
	deduct := clawback
	if deduct > account.Balance {
		deduct = account.Balance
	}
	newBalance := account.Balance - deduct
	account.Balance = newBalance
	account.LifetimeRedeemed += deduct // track clawback as redeemed for lifetime stats
	if err := tx.Save(account).Error; err != nil {
		return err
	}

	desc := fmt.Sprintf("Clawback refund %s (kumulatif Rp%d dari Rp%d)", refundReq.InvoiceNumber, totalRefunded, order.TotalAmount)
	if deduct < clawback {
		deficit := clawback - deduct
		desc += fmt.Sprintf(" — saldo tidak mencukupi, ditarik %d dari %d poin (defisit %d)", deduct, clawback, deficit)
	}
	return addLedgerEntry(tx, userID, -int64(deduct), models.LedgerTypeRefundClawback,
		"refund_request", refundReq.ID,
		desc,
		newBalance)
}

// ---- User Endpoints ----

// GetAccount returns the user's point account and lifetime stats
func (h *RewardHandler) GetAccount(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var account models.RewardPointAccount
	if err := database.DB.Where("user_id = ?", userID).First(&account).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			account = models.RewardPointAccount{UserID: userID, Balance: 0}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil akun poin"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"balance":           account.Balance,
			"lifetime_earned":   account.LifetimeEarned,
			"lifetime_redeemed": account.LifetimeRedeemed,
		},
	})
}

// GetLedger returns paginated ledger entries for the user
func (h *RewardHandler) GetLedger(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var total int64
	database.DB.Model(&models.RewardPointLedger{}).Where("user_id = ?", userID).Count(&total)

	var ledgers []models.RewardPointLedger
	if err := database.DB.Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(limit).Offset(offset).
		Find(&ledgers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil riwayat poin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": ledgers,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetRewardItems returns active reward catalog
func (h *RewardHandler) GetRewardItems(c *gin.Context) {
	var items []models.RewardItem
	if err := database.DB.Where("is_active = ?", true).
		Order("points_cost ASC, id ASC").
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil katalog reward"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

// GetRewardItem returns detail of a single reward item
func (h *RewardHandler) GetRewardItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID reward tidak valid"})
		return
	}

	var item models.RewardItem
	if err := database.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Reward tidak ditemukan"})
		return
	}
	if !item.IsActive {
		c.JSON(http.StatusNotFound, gin.H{"message": "Reward tidak tersedia"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func findRedemptionByKey(db *gorm.DB, key string, lock bool) (*models.RewardRedemption, error) {
	query := db.Preload("RewardItem").Preload("IssuedVoucher")
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var existing models.RewardRedemption
	if err := query.Where("idempotency_key = ?", key).First(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

func respondExistingRedemption(c *gin.Context, existing *models.RewardRedemption, userID uint) {
	if existing.UserID != userID {
		c.JSON(http.StatusConflict, gin.H{"message": "Idempotency key sudah digunakan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "Penukaran sudah diproses",
		"data":    existing,
	})
}

// RedeemReward processes a reward redemption
func (h *RewardHandler) RedeemReward(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		RewardItemID   uint   `json:"reward_item_id" binding:"required"`
		IdempotencyKey string `json:"idempotency_key" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data penukaran tidak valid"})
		return
	}
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)
	if input.IdempotencyKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Idempotency key wajib diisi"})
		return
	}

	// Check idempotency key first. Key hanya boleh mengembalikan data milik
	// pengguna yang sama; pengguna lain tidak boleh melihat penukaran tersebut.
	if existing, err := findRedemptionByKey(database.DB, input.IdempotencyKey, false); err == nil {
		respondExistingRedemption(c, existing, userID)
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa idempotency key"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai penukaran"})
		return
	}
	defer tx.Rollback()

	// Lock reward item terlebih dahulu agar request bersamaan untuk reward
	// yang sama berjalan berurutan tanpa gap-lock deadlock.
	var item models.RewardItem
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND is_active = ?", input.RewardItemID, true).
		First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Reward tidak ditemukan atau tidak aktif"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil reward"})
		}
		return
	}

	// Setelah menunggu lock item, request lain dengan key yang sama mungkin
	// sudah selesai. Kembalikan hasil yang sudah ada tanpa memotong poin lagi.
	if existing, err := findRedemptionByKey(tx, input.IdempotencyKey, true); err == nil {
		tx.Rollback()
		respondExistingRedemption(c, existing, userID)
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa idempotency key"})
		return
	}

	// Check stock
	if item.Stock > 0 {
		var redeemedCount int64
		tx.Model(&models.RewardRedemption{}).
			Where("reward_item_id = ? AND status = ?", item.ID, "completed").
			Count(&redeemedCount)
		if int(redeemedCount) >= item.Stock {
			c.JSON(http.StatusConflict, gin.H{"message": "Stok reward habis"})
			return
		}
	}

	// Badge yang sama hanya dapat dimiliki satu kali per pengguna.
	if item.RewardType == models.RewardTypeBadge {
		var ownedCount int64
		if err := tx.Model(&models.BadgeOwnership{}).
			Where("user_id = ? AND reward_item_id = ?", userID, item.ID).
			Count(&ownedCount).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa kepemilikan badge"})
			return
		}
		if ownedCount > 0 {
			c.JSON(http.StatusConflict, gin.H{"message": "Badge ini sudah dimiliki"})
			return
		}
	}

	// Lock point account
	account, err := getOrCreatePointAccount(tx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengunci akun poin"})
		return
	}

	if account.Balance < item.PointsCost {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Saldo poin tidak mencukupi"})
		return
	}

	// Deduct points
	newBalance := account.Balance - item.PointsCost
	account.Balance = newBalance
	account.LifetimeRedeemed += item.PointsCost
	if err := tx.Save(account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengurangi poin"})
		return
	}

	// Create ledger entry
	if err := addLedgerEntry(tx, userID, -int64(item.PointsCost), models.LedgerTypeRedeemDebit,
		"reward_item", item.ID,
		fmt.Sprintf("Penukaran reward: %s", item.Name),
		newBalance); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat ledger"})
		return
	}

	// Create redemption record
	redemption := models.RewardRedemption{
		UserID:         userID,
		RewardItemID:   item.ID,
		PointsSpent:    item.PointsCost,
		Status:         "completed",
		IdempotencyKey: input.IdempotencyKey,
	}

	// If reward is a voucher, create a user-specific voucher
	var issuedVoucherID *uint
	if item.RewardType == models.RewardTypeVoucher {
		var voucherConfig struct {
			DiscountType      string `json:"discount_type"`
			DiscountValue     uint64 `json:"discount_value"`
			MaxDiscountAmount uint64 `json:"max_discount_amount"`
			MinimumSpend      uint64 `json:"minimum_spend"`
			UsageQuota        uint64 `json:"usage_quota"`
			PerUserLimit      uint64 `json:"per_user_limit"`
			ValidityDays      int    `json:"validity_days"`
		}
		if item.Metadata != "" {
			_ = json.Unmarshal([]byte(item.Metadata), &voucherConfig)
		}

		code := strings.ToUpper(fmt.Sprintf("REWARD-%d-%d-%d", userID, item.ID, time.Now().UnixNano()%1000000))
		if len(code) > 50 {
			code = code[:50]
		}

		startsAt := time.Now()
		endsAt := startsAt.AddDate(0, 0, voucherConfig.ValidityDays)
		if voucherConfig.ValidityDays <= 0 {
			endsAt = startsAt.AddDate(0, 3, 0) // default 3 months
		}

		voucher := models.Voucher{
			Code:              code,
			DiscountType:      voucherConfig.DiscountType,
			DiscountValue:     voucherConfig.DiscountValue,
			MaxDiscountAmount: voucherConfig.MaxDiscountAmount,
			MinimumSpend:      voucherConfig.MinimumSpend,
			UsageQuota:        1,
			PerUserLimit:      1,
			StartsAt:          &startsAt,
			EndsAt:            &endsAt,
			IsActive:          true,
			AssignedUserID:    &userID,
			Scope:             VoucherScopeAll,
		}
		if voucher.DiscountType == "" {
			voucher.DiscountType = VoucherTypeNominal
		}
		if voucher.DiscountValue == 0 {
			voucher.DiscountValue = 10000 // default 10k
		}

		if err := tx.Create(&voucher).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat voucher reward"})
			return
		}
		issuedVoucherID = &voucher.ID
		redemption.IssuedVoucherID = issuedVoucherID
	}

	if err := tx.Create(&redemption).Error; err != nil {
		tx.Rollback()
		// Tangani balapan unique constraint idempotency key: bila request
		// lain sudah lebih dulu commit, kembalikan hasilnya.
		if existing, findErr := findRedemptionByKey(database.DB, input.IdempotencyKey, false); findErr == nil {
			respondExistingRedemption(c, existing, userID)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat penukaran"})
		return
	}

	// If badge, record ownership
	if item.RewardType == models.RewardTypeBadge {
		ownership := models.BadgeOwnership{
			UserID:       userID,
			RewardItemID: item.ID,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&ownership).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat kepemilikan badge"})
			return
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Penukaran gagal disimpan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Penukaran reward berhasil",
		"data":    redemption,
	})
}

// GetRedemptions returns user's redemption history
func (h *RewardHandler) GetRedemptions(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var total int64
	database.DB.Model(&models.RewardRedemption{}).Where("user_id = ?", userID).Count(&total)

	var redemptions []models.RewardRedemption
	if err := database.DB.Preload("RewardItem").Preload("IssuedVoucher").Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&redemptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil riwayat penukaran"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": redemptions,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetMyBadges mengembalikan badge yang dimiliki pengguna yang sedang login.
func (h *RewardHandler) GetMyBadges(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var ownerships []models.BadgeOwnership
	if err := database.DB.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&ownerships).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil koleksi badge",
		})
		return
	}

	if len(ownerships) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
		return
	}

	ids := make([]uint, 0, len(ownerships))
	earnedAt := make(map[uint]time.Time, len(ownerships))

	for _, ownership := range ownerships {
		ids = append(ids, ownership.RewardItemID)
		earnedAt[ownership.RewardItemID] = ownership.CreatedAt
	}

	var items []models.RewardItem
	if err := database.DB.
		Where("id IN ? AND reward_type = ?", ids, models.RewardTypeBadge).
		Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mengambil data badge",
		})
		return
	}

	itemByID := make(map[uint]models.RewardItem, len(items))
	for _, item := range items {
		itemByID[item.ID] = item
	}

	type ownedBadge struct {
		models.RewardItem
		EarnedAt time.Time `json:"earned_at"`
	}

	result := make([]ownedBadge, 0, len(ownerships))
	for _, ownership := range ownerships {
		if item, exists := itemByID[ownership.RewardItemID]; exists {
			result = append(result, ownedBadge{
				RewardItem: item,
				EarnedAt:   earnedAt[item.ID],
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

// ---- Admin Endpoints ----

func (h *RewardHandler) AdminListRewardItems(c *gin.Context) {
	query := database.DB
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		query = query.Where("name LIKE ?", "%"+q+"%")
	}
	if active := strings.TrimSpace(c.Query("is_active")); active == "true" || active == "false" {
		query = query.Where("is_active = ?", active == "true")
	}
	if rewardType := strings.TrimSpace(c.Query("reward_type")); rewardType != "" {
		query = query.Where("reward_type = ?", rewardType)
	}

	var items []models.RewardItem
	if err := query.Order("created_at DESC").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar reward"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *RewardHandler) AdminCreateRewardItem(c *gin.Context) {
	var input struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		ImageURL    string `json:"image_url"`
		RewardType  string `json:"reward_type" binding:"required"`
		PointsCost  uint64 `json:"points_cost"`
		Stock       int    `json:"stock"`
		IsActive    *bool  `json:"is_active"`
		Metadata    string `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data reward tidak valid"})
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Nama reward wajib diisi"})
		return
	}
	input.RewardType = strings.ToLower(strings.TrimSpace(input.RewardType))
	if input.RewardType != models.RewardTypeVoucher && input.RewardType != models.RewardTypeBadge {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Tipe reward harus voucher atau badge"})
		return
	}
	if input.PointsCost == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Biaya poin harus lebih dari 0"})
		return
	}
	if input.Stock < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Stok reward tidak boleh negatif"})
		return
	}
	metadata, metadataMsg, metadataStatus := normalizeRewardMetadata(input.RewardType, input.Metadata)
	if metadataMsg != "" {
		c.JSON(metadataStatus, gin.H{"message": metadataMsg})
		return
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	item := models.RewardItem{
		Name:        input.Name,
		Description: input.Description,
		ImageURL:    input.ImageURL,
		RewardType:  input.RewardType,
		PointsCost:  input.PointsCost,
		Stock:       input.Stock,
		IsActive:    isActive,
		Metadata:    metadata,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat reward"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Reward berhasil dibuat", "data": item})
}

func (h *RewardHandler) AdminGetRewardItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID reward tidak valid"})
		return
	}

	var item models.RewardItem
	if err := database.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Reward tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *RewardHandler) AdminUpdateRewardItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID reward tidak valid"})
		return
	}

	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		ImageURL    string `json:"image_url"`
		RewardType  string `json:"reward_type"`
		PointsCost  uint64 `json:"points_cost"`
		Stock       *int   `json:"stock"`
		IsActive    *bool  `json:"is_active"`
		Metadata    string `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data reward tidak valid"})
		return
	}

	tx := database.DB.Begin()
	defer tx.Rollback()

	var item models.RewardItem
	if err := tx.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Reward tidak ditemukan"})
		return
	}

	if input.Name != "" {
		item.Name = input.Name
	}
	if input.Description != "" {
		item.Description = input.Description
	}
	if input.ImageURL != "" {
		item.ImageURL = input.ImageURL
	}
	if input.RewardType != "" {
		rt := strings.ToLower(strings.TrimSpace(input.RewardType))
		if rt != models.RewardTypeVoucher && rt != models.RewardTypeBadge {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Tipe reward harus voucher atau badge"})
			return
		}
		item.RewardType = rt
	}
	if input.PointsCost > 0 {
		item.PointsCost = input.PointsCost
	}
	if input.Stock != nil {
		if *input.Stock < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Stok reward tidak boleh negatif"})
			return
		}
		item.Stock = *input.Stock
	}
	if input.IsActive != nil {
		item.IsActive = *input.IsActive
	}
	if input.Metadata != "" {
		metadata, metadataMsg, metadataStatus := normalizeRewardMetadata(item.RewardType, input.Metadata)
		if metadataMsg != "" {
			c.JSON(metadataStatus, gin.H{"message": metadataMsg})
			return
		}
		item.Metadata = metadata
	} else if input.RewardType != "" && item.RewardType == models.RewardTypeVoucher {
		// Perubahan tipe ke voucher tetap harus memiliki metadata voucher valid.
		metadata, metadataMsg, metadataStatus := normalizeRewardMetadata(item.RewardType, item.Metadata)
		if metadataMsg != "" {
			c.JSON(metadataStatus, gin.H{"message": metadataMsg})
			return
		}
		item.Metadata = metadata
	}

	if err := tx.Save(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah reward"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan perubahan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reward berhasil diubah", "data": item})
}

func (h *RewardHandler) AdminSetRewardItemStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID reward tidak valid"})
		return
	}

	var input struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status aktif reward wajib diisi"})
		return
	}

	var item models.RewardItem
	if err := database.DB.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Reward tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil reward"})
		}
		return
	}
	if err := database.DB.Model(&item).Update("is_active", *input.IsActive).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah status reward"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Status reward berhasil diubah", "data": item})
}

func (h *RewardHandler) AdminListRedemptions(c *gin.Context) {
	query := database.DB.Preload("User").Preload("RewardItem").Preload("IssuedVoucher")
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}
	if rewardItemID := strings.TrimSpace(c.Query("reward_item_id")); rewardItemID != "" {
		if parsedID, err := strconv.ParseUint(rewardItemID, 10, 64); err == nil && parsedID > 0 {
			query = query.Where("reward_redemptions.reward_item_id = ?", parsedID)
		}
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}
	offset := (page - 1) * limit

	var total int64
	query.Model(&models.RewardRedemption{}).Count(&total)

	var redemptions []models.RewardRedemption
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&redemptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil penukaran"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": redemptions,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *RewardHandler) AdminListPointAccounts(c *gin.Context) {
	query := database.DB.Preload("User")
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + q + "%"
		query = query.Joins("JOIN users u ON u.id = reward_point_accounts.user_id").
			Where("u.name LIKE ? OR u.email LIKE ?", like, like)
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}
	offset := (page - 1) * limit

	var total int64
	query.Model(&models.RewardPointAccount{}).Count(&total)

	var accounts []models.RewardPointAccount
	if err := query.Order("balance DESC").Limit(limit).Offset(offset).Find(&accounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil akun poin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": accounts,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *RewardHandler) AdminGetPointAccountLedger(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID pengguna tidak valid"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}
	offset := (page - 1) * limit

	var total int64
	database.DB.Model(&models.RewardPointLedger{}).Where("user_id = ?", userID).Count(&total)

	var ledgers []models.RewardPointLedger
	if err := database.DB.Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(limit).Offset(offset).
		Find(&ledgers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil ledger poin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": ledgers,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *RewardHandler) AdminAdjustPoints(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID pengguna tidak valid"})
		return
	}

	var input struct {
		Amount  int64  `json:"amount" binding:"required"` // positive = add, negative = deduct
		Reason  string `json:"reason" binding:"required"`
		RefType string `json:"reference_type"`
		RefID   uint   `json:"reference_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data penyesuaian tidak valid"})
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if input.Reason == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Alasan penyesuaian wajib diisi"})
		return
	}
	if input.Amount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Jumlah penyesuaian tidak boleh nol"})
		return
	}

	adminID := c.MustGet("userID").(uint)

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai penyesuaian"})
		return
	}
	defer tx.Rollback()

	account, err := getOrCreatePointAccount(tx, uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengunci akun poin"})
		return
	}

	newBalance := int64(account.Balance) + input.Amount
	if newBalance < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Penyesuaian akan membuat saldo negatif"})
		return
	}

	account.Balance = uint64(newBalance)
	if input.Amount > 0 {
		account.LifetimeEarned += uint64(input.Amount)
	} else {
		account.LifetimeRedeemed += uint64(-input.Amount)
	}
	if err := tx.Save(account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui saldo"})
		return
	}

	desc := fmt.Sprintf("Penyesuaian admin: %s (oleh admin #%d)", input.Reason, adminID)
	if input.RefType != "" && input.RefID > 0 {
		desc += fmt.Sprintf(" [%s #%d]", input.RefType, input.RefID)
	}

	if err := addLedgerEntry(tx, uint(userID), input.Amount, models.LedgerTypeAdminAdjustment,
		input.RefType, input.RefID,
		desc,
		uint64(newBalance)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mencatat ledger"})
		return
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Penyesuaian gagal disimpan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Penyesuaian poin berhasil", "data": gin.H{
		"user_id":     userID,
		"new_balance": newBalance,
		"adjustment":  input.Amount,
	}})
}
