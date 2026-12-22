package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	VoucherTypeNominal    = "nominal"
	VoucherTypePercentage = "percentage"

	VoucherScopeAll        = "all"
	VoucherScopeGames      = "games"
	VoucherScopeCategories = "categories"

	VoucherStateReserved = "reserved"
	VoucherStateConsumed = "consumed"
	VoucherStateReleased = "released"
)

type VoucherHandler struct{}

func NewVoucherHandler() *VoucherHandler {
	return &VoucherHandler{}
}

func normalizeVoucherCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func isValidVoucherCode(code string) bool {
	if code == "" || len(code) > 50 {
		return false
	}
	for _, char := range code {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '-' && char != '_' {
			return false
		}
	}
	return true
}

// validateVoucherUsable memeriksa syarat voucher yang tidak bergantung pada
// kuota/pemakaian. Mengembalikan pesan error ("" bila valid).
// MinimumSpend dibandingkan terhadap subtotal item yang memenuhi syarat scope.
func validateVoucherUsable(v *models.Voucher, eligibleSubtotal uint64, now time.Time) string {
	if !v.IsActive {
		return "Voucher tidak aktif"
	}
	if v.StartsAt != nil && now.Before(*v.StartsAt) {
		return "Voucher belum berlaku"
	}
	if v.EndsAt != nil && now.After(*v.EndsAt) {
		return "Voucher telah kedaluwarsa"
	}
	switch v.DiscountType {
	case VoucherTypeNominal:
		if v.DiscountValue == 0 {
			return "Nilai diskon voucher tidak valid"
		}
	case VoucherTypePercentage:
		if v.DiscountValue == 0 || v.DiscountValue > 100 {
			return "Nilai diskon voucher tidak valid"
		}
	default:
		return "Jenis diskon voucher tidak valid"
	}
	if eligibleSubtotal == 0 {
		return "Tidak ada item yang memenuhi syarat voucher"
	}
	if eligibleSubtotal < v.MinimumSpend {
		return "Minimum pembelian voucher belum terpenuhi"
	}
	return ""
}

// computeVoucherDiscount menghitung diskon dari subtotal yang memenuhi syarat.
// Hasil selalu dalam rentang [0, eligibleSubtotal].
func computeVoucherDiscount(v *models.Voucher, eligibleSubtotal uint64) uint64 {
	var discount uint64
	switch v.DiscountType {
	case VoucherTypeNominal:
		discount = v.DiscountValue
	case VoucherTypePercentage:
		discount = eligibleSubtotal * v.DiscountValue / 100
	default:
		return 0
	}
	if v.MaxDiscountAmount > 0 && discount > v.MaxDiscountAmount {
		discount = v.MaxDiscountAmount
	}
	if discount > eligibleSubtotal {
		discount = eligibleSubtotal
	}
	return discount
}

// allocateVoucherDiscount membagi diskon secara proporsional terhadap
// subtotal item yang memenuhi syarat (item tidak eligible bernilai 0 pada
// input). Sisa pembagian diberikan satu per satu kepada item dengan sisa
// pecahan terbesar (tie-break indeks terkecil) sehingga total alokasi
// selalu sama persis dengan diskon.
func allocateVoucherDiscount(discount uint64, eligibleSubtotals []uint64) []uint64 {
	allocations := make([]uint64, len(eligibleSubtotals))
	var eligibleTotal uint64
	for _, subtotal := range eligibleSubtotals {
		eligibleTotal += subtotal
	}
	if discount == 0 || eligibleTotal == 0 {
		return allocations
	}

	type remainder struct {
		index    int
		fraction uint64
	}
	remainders := make([]remainder, 0, len(eligibleSubtotals))
	var allocated uint64
	for i, subtotal := range eligibleSubtotals {
		if subtotal == 0 {
			continue
		}
		product := discount * subtotal
		share := product / eligibleTotal
		allocations[i] = share
		allocated += share
		remainders = append(remainders, remainder{index: i, fraction: product % eligibleTotal})
	}

	// Urutkan sisa terbesar dulu; stabil terhadap indeks untuk hasil deterministik.
	for i := 0; i < len(remainders); i++ {
		for j := i + 1; j < len(remainders); j++ {
			if remainders[j].fraction > remainders[i].fraction {
				remainders[i], remainders[j] = remainders[j], remainders[i]
			}
		}
	}
	for _, r := range remainders {
		if allocated >= discount {
			break
		}
		allocations[r.index]++
		allocated++
	}
	return allocations
}

// voucherEligibleGameIDs mengembalikan himpunan gameID yang memenuhi scope
// voucher. Nilai nil berarti semua game memenuhi syarat (scope all).
func voucherEligibleGameIDs(tx *gorm.DB, v *models.Voucher) (map[uint]bool, error) {
	switch v.Scope {
	case VoucherScopeAll, "":
		return nil, nil
	case VoucherScopeGames:
		var games []models.Game
		if err := tx.Model(v).Association("Games").Find(&games); err != nil {
			return nil, err
		}
		set := make(map[uint]bool, len(games))
		for _, game := range games {
			set[game.ID] = true
		}
		return set, nil
	case VoucherScopeCategories:
		var categories []models.Category
		if err := tx.Model(v).Association("Categories").Find(&categories); err != nil {
			return nil, err
		}
		categoryIDs := make([]uint, 0, len(categories))
		for _, category := range categories {
			categoryIDs = append(categoryIDs, category.ID)
		}
		set := make(map[uint]bool)
		if len(categoryIDs) == 0 {
			return set, nil
		}
		var gameIDs []uint
		if err := tx.Model(&models.GameCategory{}).
			Where("category_id IN ?", categoryIDs).
			Pluck("game_id", &gameIDs).Error; err != nil {
			return nil, err
		}
		for _, gameID := range gameIDs {
			set[gameID] = true
		}
		return set, nil
	default:
		return nil, errors.New("scope voucher tidak dikenal")
	}
}

func voucherGameEligible(eligibleSet map[uint]bool, gameID uint) bool {
	if eligibleSet == nil {
		return true
	}
	return eligibleSet[gameID]
}

type voucherCartLine struct {
	GameID   uint
	Subtotal uint64
}

// voucherUsageError memeriksa kuota global, batas per pengguna, dan
// kepemilikan voucher khusus pengguna. Dipakai preview dan reservasi.
func voucherUsageError(tx *gorm.DB, v *models.Voucher, userID uint) (string, int) {
	if v.AssignedUserID != nil && *v.AssignedUserID != userID {
		return "Voucher ini khusus untuk pengguna tertentu", http.StatusUnprocessableEntity
	}
	if v.UsageQuota > 0 && v.UsedCount >= v.UsageQuota {
		return "Kuota voucher telah habis", http.StatusConflict
	}
	if v.PerUserLimit > 0 {
		var count int64
		if err := tx.Model(&models.VoucherRedemption{}).
			Where("voucher_id = ? AND user_id = ? AND state IN ?", v.ID, userID,
				[]string{VoucherStateReserved, VoucherStateConsumed}).
			Count(&count).Error; err != nil {
			return "Gagal memeriksa penggunaan voucher", http.StatusInternalServerError
		}
		if uint64(count) >= v.PerUserLimit {
			return "Batas penggunaan voucher untuk akun Anda telah tercapai", http.StatusUnprocessableEntity
		}
	}
	return "", 0
}

// PreviewVoucher menghitung diskon berdasarkan cart di database tanpa
// mengurangi kuota atau membuat redemption. Wajib autentikasi.
// POST /api/vouchers/preview
func (h *VoucherHandler) PreviewVoucher(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Kode voucher wajib diisi"})
		return
	}
	code := normalizeVoucherCode(input.Code)

	var voucher models.Voucher
	if err := database.DB.Where("code = ?", code).First(&voucher).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Voucher tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa voucher"})
		return
	}

	var cartItems []models.GameCartItem
	if err := database.DB.Preload("Game").Where("user_id = ?", userID).Find(&cartItems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil keranjang"})
		return
	}
	if len(cartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Keranjang game masih kosong"})
		return
	}

	eligibleSet, err := voucherEligibleGameIDs(database.DB, &voucher)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa scope voucher"})
		return
	}

	var subtotal, eligibleSubtotal uint64
	for _, cart := range cartItems {
		if cart.Game == nil {
			continue
		}
		price := effectiveGamePrice(cart.Game, time.Now()) * uint64(cart.Quantity)
		subtotal += price
		if voucherGameEligible(eligibleSet, cart.GameID) {
			eligibleSubtotal += price
		}
	}

	if message := validateVoucherUsable(&voucher, eligibleSubtotal, time.Now()); message != "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": message})
		return
	}
	if message, status := voucherUsageError(database.DB, &voucher, userID); message != "" {
		c.JSON(status, gin.H{"message": message})
		return
	}

	discount := computeVoucherDiscount(&voucher, eligibleSubtotal)
	if discount == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Voucher tidak memberikan diskon untuk isi keranjang saat ini"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Voucher valid",
		"data": gin.H{
			"voucher_code":      voucher.Code,
			"discount_type":     voucher.DiscountType,
			"subtotal":          subtotal,
			"eligible_subtotal": eligibleSubtotal,
			"discount_amount":   discount,
			"total_amount":      subtotal - discount,
		},
	})
}

type voucherReservation struct {
	Voucher     models.Voucher
	Discount    uint64
	Allocations []uint64 // per indeks item cart, sejajar dengan urutan item transaksi
}

// reserveVoucher mengunci baris voucher (FOR UPDATE) di dalam tx checkout,
// memvalidasi seluruh syarat, menghitung diskon dan alokasi, serta
// menaikkan used_count secara atomik bersyarat kuota. Redemption dibuat
// oleh pemanggil setelah transaksi memiliki ID. Bila rawCode kosong,
// mengembalikan (nil, "", 0) tanpa voucher.
func reserveVoucher(tx *gorm.DB, userID uint, rawCode string, lines []voucherCartLine) (*voucherReservation, string, int) {
	code := normalizeVoucherCode(rawCode)
	if code == "" {
		return nil, "", 0
	}

	var voucher models.Voucher
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("code = ?", code).First(&voucher).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "Voucher tidak ditemukan", http.StatusNotFound
		}
		return nil, "Gagal memeriksa voucher", http.StatusInternalServerError
	}

	eligibleSet, err := voucherEligibleGameIDs(tx, &voucher)
	if err != nil {
		return nil, "Gagal memeriksa scope voucher", http.StatusInternalServerError
	}

	eligibleSubtotals := make([]uint64, len(lines))
	var eligibleSubtotal uint64
	for i, line := range lines {
		if voucherGameEligible(eligibleSet, line.GameID) {
			eligibleSubtotals[i] = line.Subtotal
			eligibleSubtotal += line.Subtotal
		}
	}

	if message := validateVoucherUsable(&voucher, eligibleSubtotal, time.Now()); message != "" {
		return nil, message, http.StatusUnprocessableEntity
	}
	if message, status := voucherUsageError(tx, &voucher, userID); message != "" {
		return nil, message, status
	}

	discount := computeVoucherDiscount(&voucher, eligibleSubtotal)
	if discount == 0 {
		return nil, "Voucher tidak memberikan diskon untuk isi keranjang saat ini", http.StatusUnprocessableEntity
	}

	// Naikkan used_count secara bersyarat agar kuota tidak terlampaui
	// oleh request bersamaan; baris voucher sudah terkunci FOR UPDATE.
	update := tx.Model(&models.Voucher{}).Where("id = ?", voucher.ID)
	if voucher.UsageQuota > 0 {
		update = update.Where("used_count < ?", voucher.UsageQuota)
	}
	result := update.UpdateColumn("used_count", gorm.Expr("used_count + 1"))
	if result.Error != nil {
		return nil, "Gagal memesan voucher", http.StatusInternalServerError
	}
	if result.RowsAffected != 1 {
		return nil, "Kuota voucher telah habis", http.StatusConflict
	}
	voucher.UsedCount++

	return &voucherReservation{
		Voucher:     voucher,
		Discount:    discount,
		Allocations: allocateVoucherDiscount(discount, eligibleSubtotals),
	}, "", 0
}

type voucherAllocationEntry struct {
	ItemID         uint   `json:"item_id"`
	DiscountAmount uint64 `json:"discount_amount"`
}

// createVoucherRedemption menyimpan redemption untuk transaksi yang baru
// dibuat. State awal consumed bila pembayaran langsung selesai (total 0),
// selain itu reserved.
func createVoucherRedemption(tx *gorm.DB, userID uint, res *voucherReservation, transactionID uint, itemIDs []uint, consumed bool) error {
	entries := make([]voucherAllocationEntry, 0, len(itemIDs))
	for i, itemID := range itemIDs {
		if i < len(res.Allocations) && res.Allocations[i] > 0 {
			entries = append(entries, voucherAllocationEntry{ItemID: itemID, DiscountAmount: res.Allocations[i]})
		}
	}
	rawAllocation, err := json.Marshal(entries)
	if err != nil {
		return err
	}

	state := VoucherStateReserved
	if consumed {
		state = VoucherStateConsumed
	}

	return tx.Create(&models.VoucherRedemption{
		VoucherID:         res.Voucher.ID,
		UserID:            userID,
		GameTransactionID: transactionID,
		CodeSnapshot:      res.Voucher.Code,
		DiscountAmount:    res.Discount,
		State:             state,
		Allocation:        string(rawAllocation),
	}).Error
}

// consumeVoucherRedemption mengubah reservasi menjadi consumed secara
// idempoten di dalam tx pemanggil.
func consumeVoucherRedemption(tx *gorm.DB, transactionID uint) error {
	return tx.Model(&models.VoucherRedemption{}).
		Where("game_transaction_id = ? AND state = ?", transactionID, VoucherStateReserved).
		Update("state", VoucherStateConsumed).Error
}

// releaseVoucherRedemption melepaskan reservasi (reserved -> released) dan
// mengembalikan satu kuota di dalam tx pemanggil. No-op bila redemption
// sudah consumed/released atau tidak ada.
func releaseVoucherRedemption(tx *gorm.DB, transactionID uint) error {
	var redemption models.VoucherRedemption
	err := tx.Where("game_transaction_id = ? AND state = ?", transactionID, VoucherStateReserved).
		First(&redemption).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if err := tx.Model(&models.VoucherRedemption{}).Where("id = ?", redemption.ID).
		Update("state", VoucherStateReleased).Error; err != nil {
		return err
	}
	return tx.Model(&models.Voucher{}).Where("id = ? AND used_count > 0", redemption.VoucherID).
		UpdateColumn("used_count", gorm.Expr("used_count - 1")).Error
}

// parseVoucherAllocation membaca snapshot alokasi per item dari redemption.
func parseVoucherAllocation(raw string) map[uint]uint64 {
	allocations := make(map[uint]uint64)
	if strings.TrimSpace(raw) == "" {
		return allocations
	}
	var entries []voucherAllocationEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return allocations
	}
	for _, entry := range entries {
		allocations[entry.ItemID] += entry.DiscountAmount
	}
	return allocations
}

// loadVoucherAllocation mengambil alokasi diskon per item untuk satu
// transaksi. Transaksi tanpa voucher menghasilkan map kosong.
func loadVoucherAllocation(tx *gorm.DB, transactionID uint) (map[uint]uint64, error) {
	var redemption models.VoucherRedemption
	err := tx.Where("game_transaction_id = ?", transactionID).First(&redemption).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return make(map[uint]uint64), nil
		}
		return nil, err
	}
	return parseVoucherAllocation(redemption.Allocation), nil
}

// voucherNetItemAmount adalah nominal item setelah dikurangi alokasi
// diskon voucher. Tanpa voucher nilainya sama dengan subtotal lama.
func voucherNetItemAmount(itemSubtotal uint64, allocations map[uint]uint64, itemID uint) uint64 {
	discount := allocations[itemID]
	if discount >= itemSubtotal {
		return 0
	}
	return itemSubtotal - discount
}

// ---- Admin ----

type voucherInput struct {
	Code              string     `json:"code" binding:"required"`
	DiscountType      string     `json:"discount_type" binding:"required"`
	DiscountValue     uint64     `json:"discount_value"`
	MaxDiscountAmount uint64     `json:"max_discount_amount"`
	MinimumSpend      uint64     `json:"minimum_spend"`
	UsageQuota        uint64     `json:"usage_quota"`
	PerUserLimit      *uint64    `json:"per_user_limit"`
	StartsAt          *time.Time `json:"starts_at"`
	EndsAt            *time.Time `json:"ends_at"`
	IsActive          *bool      `json:"is_active"`
	AssignedUserID    *uint      `json:"assigned_user_id"`
	Scope             string     `json:"scope"`
	GameIDs           []uint     `json:"game_ids"`
	CategoryIDs       []uint     `json:"category_ids"`
}

func validateVoucherInput(input *voucherInput) string {
	input.Code = normalizeVoucherCode(input.Code)
	if !isValidVoucherCode(input.Code) {
		return "Kode voucher tidak valid"
	}
	input.DiscountType = strings.ToLower(strings.TrimSpace(input.DiscountType))
	switch input.DiscountType {
	case VoucherTypeNominal:
		if input.DiscountValue == 0 {
			return "Nilai diskon nominal wajib lebih besar dari 0"
		}
	case VoucherTypePercentage:
		if input.DiscountValue == 0 || input.DiscountValue > 100 {
			return "Nilai diskon persentase harus antara 1 sampai 100"
		}
	default:
		return "Jenis diskon voucher tidak valid"
	}
	input.Scope = strings.ToLower(strings.TrimSpace(input.Scope))
	if input.Scope == "" {
		input.Scope = VoucherScopeAll
	}
	switch input.Scope {
	case VoucherScopeAll:
	case VoucherScopeGames:
		if len(input.GameIDs) == 0 {
			return "Voucher scope games wajib memiliki daftar game"
		}
	case VoucherScopeCategories:
		if len(input.CategoryIDs) == 0 {
			return "Voucher scope categories wajib memiliki daftar kategori"
		}
	default:
		return "Scope voucher tidak valid"
	}
	if input.StartsAt != nil && input.EndsAt != nil && !input.EndsAt.After(*input.StartsAt) {
		return "Periode voucher tidak valid: ends_at harus setelah starts_at"
	}
	return ""
}

func voucherInputToModel(input *voucherInput) models.Voucher {
	perUserLimit := uint64(1)
	if input.PerUserLimit != nil {
		perUserLimit = *input.PerUserLimit
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	return models.Voucher{
		Code:              input.Code,
		DiscountType:      input.DiscountType,
		DiscountValue:     input.DiscountValue,
		MaxDiscountAmount: input.MaxDiscountAmount,
		MinimumSpend:      input.MinimumSpend,
		UsageQuota:        input.UsageQuota,
		PerUserLimit:      perUserLimit,
		StartsAt:          input.StartsAt,
		EndsAt:            input.EndsAt,
		IsActive:          isActive,
		AssignedUserID:    input.AssignedUserID,
		Scope:             input.Scope,
	}
}

func applyVoucherScope(tx *gorm.DB, voucher *models.Voucher, input *voucherInput) error {
	games := make([]models.Game, 0, len(input.GameIDs))
	for _, id := range input.GameIDs {
		games = append(games, models.Game{ID: id})
	}
	if err := tx.Model(voucher).Association("Games").Replace(games); err != nil {
		return err
	}
	categories := make([]models.Category, 0, len(input.CategoryIDs))
	for _, id := range input.CategoryIDs {
		categories = append(categories, models.Category{ID: id})
	}
	return tx.Model(voucher).Association("Categories").Replace(categories)
}

func voucherScopeIDsExist(tx *gorm.DB, input *voucherInput) string {
	if input.Scope == VoucherScopeGames && len(input.GameIDs) > 0 {
		var count int64
		tx.Model(&models.Game{}).Where("id IN ?", input.GameIDs).Count(&count)
		if uint64(count) != uint64(len(uniqueUintIDs(input.GameIDs))) {
			return "Ada game pada scope voucher yang tidak ditemukan"
		}
	}
	if input.Scope == VoucherScopeCategories && len(input.CategoryIDs) > 0 {
		var count int64
		tx.Model(&models.Category{}).Where("id IN ?", input.CategoryIDs).Count(&count)
		if uint64(count) != uint64(len(uniqueUintIDs(input.CategoryIDs))) {
			return "Ada kategori pada scope voucher yang tidak ditemukan"
		}
	}
	if input.AssignedUserID != nil {
		var count int64
		tx.Model(&models.User{}).Where("id = ?", *input.AssignedUserID).Count(&count)
		if count == 0 {
			return "Pengguna khusus voucher tidak ditemukan"
		}
	}
	return ""
}

func uniqueUintIDs(ids []uint) []uint {
	seen := make(map[uint]bool, len(ids))
	result := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}
	return result
}

// GET /api/admin/vouchers
func (h *VoucherHandler) AdminListVouchers(c *gin.Context) {
	query := database.DB.Preload("Games").Preload("Categories").Preload("AssignedUser")
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		query = query.Where("code LIKE ?", "%"+normalizeVoucherCode(q)+"%")
	}
	if active := strings.TrimSpace(c.Query("is_active")); active == "true" || active == "false" {
		query = query.Where("is_active = ?", active == "true")
	}

	var vouchers []models.Voucher
	if err := query.Order("created_at DESC").Find(&vouchers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil daftar voucher"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vouchers})
}

// POST /api/admin/vouchers
func (h *VoucherHandler) AdminCreateVoucher(c *gin.Context) {
	var input voucherInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data voucher tidak valid"})
		return
	}
	if message := validateVoucherInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	input.GameIDs = uniqueUintIDs(input.GameIDs)
	input.CategoryIDs = uniqueUintIDs(input.CategoryIDs)

	tx := database.DB.Begin()
	defer tx.Rollback()
	if message := voucherScopeIDsExist(tx, &input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	var existing int64
	tx.Model(&models.Voucher{}).Where("code = ?", input.Code).Count(&existing)
	if existing > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Kode voucher sudah digunakan"})
		return
	}

	voucher := voucherInputToModel(&input)
	if err := tx.Create(&voucher).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Gagal membuat voucher"})
		return
	}
	// GORM menerapkan default kolom (true) untuk nilai false pada Create;
	// pastikan status yang diminta admin tertulis persis.
	if input.IsActive != nil {
		if err := tx.Model(&voucher).Update("is_active", *input.IsActive).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan status voucher"})
			return
		}
		voucher.IsActive = *input.IsActive
	}
	if err := applyVoucherScope(tx, &voucher, &input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan scope voucher"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal membuat voucher"})
		return
	}

	if err := database.DB.Preload("Games").Preload("Categories").First(&voucher, voucher.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil voucher yang dibuat"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Voucher berhasil dibuat", "data": voucher})
}

// GET /api/admin/vouchers/:id
func (h *VoucherHandler) AdminGetVoucher(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID voucher tidak valid"})
		return
	}
	var voucher models.Voucher
	if err := database.DB.Preload("Games").Preload("Categories").Preload("AssignedUser").
		First(&voucher, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Voucher tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": voucher})
}

// PUT /api/admin/vouchers/:id
func (h *VoucherHandler) AdminUpdateVoucher(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID voucher tidak valid"})
		return
	}
	var input voucherInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Data voucher tidak valid"})
		return
	}
	if message := validateVoucherInput(&input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	input.GameIDs = uniqueUintIDs(input.GameIDs)
	input.CategoryIDs = uniqueUintIDs(input.CategoryIDs)

	tx := database.DB.Begin()
	defer tx.Rollback()

	var voucher models.Voucher
	if err := tx.First(&voucher, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Voucher tidak ditemukan"})
		return
	}
	if message := voucherScopeIDsExist(tx, &input); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}
	var duplicated int64
	tx.Model(&models.Voucher{}).Where("code = ? AND id <> ?", input.Code, id).Count(&duplicated)
	if duplicated > 0 {
		c.JSON(http.StatusConflict, gin.H{"message": "Kode voucher sudah digunakan"})
		return
	}

	updated := voucherInputToModel(&input)
	updated.ID = voucher.ID
	updated.UsedCount = voucher.UsedCount
	if err := tx.Model(&voucher).Updates(map[string]interface{}{
		"code":                updated.Code,
		"discount_type":       updated.DiscountType,
		"discount_value":      updated.DiscountValue,
		"max_discount_amount": updated.MaxDiscountAmount,
		"minimum_spend":       updated.MinimumSpend,
		"usage_quota":         updated.UsageQuota,
		"per_user_limit":      updated.PerUserLimit,
		"starts_at":           updated.StartsAt,
		"ends_at":             updated.EndsAt,
		"is_active":           updated.IsActive,
		"assigned_user_id":    updated.AssignedUserID,
		"scope":               updated.Scope,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah voucher"})
		return
	}
	voucher = updated
	if err := applyVoucherScope(tx, &voucher, &input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan scope voucher"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah voucher"})
		return
	}

	if err := database.DB.Preload("Games").Preload("Categories").Preload("AssignedUser").
		First(&voucher, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil voucher yang diubah"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Voucher berhasil diubah", "data": voucher})
}

// PATCH /api/admin/vouchers/:id/status
func (h *VoucherHandler) AdminSetVoucherStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID voucher tidak valid"})
		return
	}
	var input struct {
		IsActive *bool `json:"is_active" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status aktif voucher wajib diisi"})
		return
	}
	result := database.DB.Model(&models.Voucher{}).Where("id = ?", id).
		Update("is_active", *input.IsActive)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengubah status voucher"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Voucher tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Status voucher berhasil diubah"})
}

// GET /api/admin/vouchers/:id/redemptions
func (h *VoucherHandler) AdminListVoucherRedemptions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID voucher tidak valid"})
		return
	}
	var count int64
	database.DB.Model(&models.Voucher{}).Where("id = ?", id).Count(&count)
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Voucher tidak ditemukan"})
		return
	}

	var redemptions []models.VoucherRedemption
	if err := database.DB.Preload("User").Where("voucher_id = ?", id).
		Order("created_at DESC").Find(&redemptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil penggunaan voucher"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": redemptions})
}

// ---- Redeem Code & My Vouchers ----

const (
	MyVoucherSourceReward     = models.VoucherSourceReward
	MyVoucherSourceRedeemCode = models.VoucherSourceRedeemCode
	MyVoucherSourceAssigned   = models.VoucherSourceAssigned

	MyVoucherStatusAvailable = "available"
	MyVoucherStatusReserved  = "reserved"
	MyVoucherStatusUsed      = "used"
	MyVoucherStatusExpired   = "expired"
)

// validateVoucherClaimable memeriksa kelayakan voucher untuk diklaim tanpa
// melihat keranjang: aktif, dalam periode, dan konfigurasi diskon valid.
func validateVoucherClaimable(v *models.Voucher, now time.Time) (string, int) {
	if !v.IsActive {
		return "Voucher tidak aktif", http.StatusUnprocessableEntity
	}
	if v.StartsAt != nil && now.Before(*v.StartsAt) {
		return "Voucher belum berlaku", http.StatusUnprocessableEntity
	}
	if v.EndsAt != nil && now.After(*v.EndsAt) {
		return "Voucher telah kedaluwarsa", http.StatusUnprocessableEntity
	}
	switch v.DiscountType {
	case VoucherTypeNominal:
		if v.DiscountValue == 0 {
			return "Nilai diskon voucher tidak valid", http.StatusUnprocessableEntity
		}
	case VoucherTypePercentage:
		if v.DiscountValue == 0 || v.DiscountValue > 100 {
			return "Nilai diskon voucher tidak valid", http.StatusUnprocessableEntity
		}
	default:
		return "Jenis diskon voucher tidak valid", http.StatusUnprocessableEntity
	}
	return "", 0
}

func isVoucherDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate entry") || strings.Contains(message, "error 1062")
}

// RedeemVoucher mengklaim sebuah voucher berdasarkan kode ke kepemilikan
// pengguna (VoucherClaim). Tidak menaikkan used_count; kuota tetap dikonsumsi
// oleh mekanisme reservasi checkout. UserID diambil dari JWT.
// POST /api/vouchers/redeem
func (h *VoucherHandler) RedeemVoucher(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var input struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Kode voucher wajib diisi"})
		return
	}
	code := normalizeVoucherCode(input.Code)
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Kode voucher wajib diisi"})
		return
	}
	if !isValidVoucherCode(code) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Kode voucher tidak valid"})
		return
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memproses klaim voucher"})
		return
	}
	defer tx.Rollback()

	var voucher models.Voucher
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("code = ?", code).First(&voucher).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Voucher tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa voucher"})
		return
	}

	// Voucher khusus pengguna lain tidak boleh diklaim.
	if voucher.AssignedUserID != nil && *voucher.AssignedUserID != userID {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": "Voucher ini khusus untuk pengguna tertentu"})
		return
	}

	// Voucher yang sudah dimiliki lewat penugasan langsung (termasuk hadiah
	// Rewards) tidak perlu diklaim lagi.
	if voucher.AssignedUserID != nil && *voucher.AssignedUserID == userID {
		c.JSON(http.StatusConflict, gin.H{"message": "Voucher ini sudah menjadi milik Anda"})
		return
	}

	var existingClaim models.VoucherClaim
	if err := tx.Where("user_id = ? AND voucher_id = ?", userID, voucher.ID).
		First(&existingClaim).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Voucher sudah pernah Anda klaim"})
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa klaim voucher"})
		return
	}

	now := time.Now()
	if message, status := validateVoucherClaimable(&voucher, now); message != "" {
		c.JSON(status, gin.H{"message": message})
		return
	}
	if voucher.UsageQuota > 0 && voucher.UsedCount >= voucher.UsageQuota {
		c.JSON(http.StatusConflict, gin.H{"message": "Kuota voucher telah habis"})
		return
	}

	// Aturan batas per pengguna yang sama dengan alur checkout
	// (VoucherRedemption reserved/consumed), tanpa mengubah used_count.
	if message, status := voucherUsageError(tx, &voucher, userID); message != "" {
		c.JSON(status, gin.H{"message": message})
		return
	}

	claim := models.VoucherClaim{
		UserID:    userID,
		VoucherID: voucher.ID,
		Source:    MyVoucherSourceRedeemCode,
		ClaimedAt: now,
	}
	if err := tx.Create(&claim).Error; err != nil {
		if isVoucherDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{"message": "Voucher sudah pernah Anda klaim"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan klaim voucher"})
		return
	}
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyelesaikan klaim voucher"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Voucher berhasil diklaim",
		"data":    voucher,
	})
}

// myVoucherResponse adalah representasi voucher milik pengguna pada
// GET /api/vouchers/my. Status dan sumber selalu did derivasi backend.
type myVoucherResponse struct {
	ID                uint              `json:"id"`
	Code              string            `json:"code"`
	DiscountType      string            `json:"discount_type"`
	DiscountValue     uint64            `json:"discount_value"`
	MaxDiscountAmount uint64            `json:"max_discount_amount"`
	MinimumSpend      uint64            `json:"minimum_spend"`
	UsageQuota        uint64            `json:"usage_quota"`
	UsedCount         uint64            `json:"used_count"`
	PerUserLimit      uint64            `json:"per_user_limit"`
	StartsAt          *time.Time        `json:"starts_at"`
	EndsAt            *time.Time        `json:"ends_at"`
	IsActive          bool              `json:"is_active"`
	Scope             string            `json:"scope"`
	Games             []models.Game     `json:"games,omitempty"`
	Categories        []models.Category `json:"categories,omitempty"`
	Source            string            `json:"source"`
	Status            string            `json:"status"`
	IsUsable          bool              `json:"is_usable"`
	UnavailableReason string            `json:"unavailable_reason,omitempty"`
	ClaimedAt         *time.Time        `json:"claimed_at,omitempty"`
}

type myVoucherUsage struct {
	reserved bool
	consumed bool
	active   uint64
}

func myVoucherDiscountConfigValid(v *models.Voucher) bool {
	switch v.DiscountType {
	case VoucherTypeNominal:
		return v.DiscountValue > 0
	case VoucherTypePercentage:
		return v.DiscountValue > 0 && v.DiscountValue <= 100
	default:
		return false
	}
}

// ListMyVouchers mengembalikan voucher milik pengguna login: voucher dengan
// assigned_user_id = userID (termasuk hadiah Rewards) atau voucher yang
// diklaim lewat VoucherClaim milik userID. Read-only, tanpa efek samping.
//
// Urutan prioritas status:
//  1. used     : ada VoucherRedemption milik user berstatus consumed
//  2. reserved : ada VoucherRedemption milik user berstatus reserved
//  3. expired  : voucher non-aktif atau ends_at sudah lewat
//  4. available: selain kondisi di atas
//
// is_usable menandai apakah voucher dapat langsung dipakai pada checkout saat
// ini; bila false, unavailable_reason menjelaskan penyebabnya.
//
// GET /api/vouchers/my
func (h *VoucherHandler) ListMyVouchers(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var claims []models.VoucherClaim
	if err := database.DB.Where("user_id = ?", userID).Find(&claims).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil voucher Anda"})
		return
	}
	claimByVoucher := make(map[uint]models.VoucherClaim, len(claims))
	claimedIDs := make([]uint, 0, len(claims))
	for _, claim := range claims {
		claimByVoucher[claim.VoucherID] = claim
		claimedIDs = append(claimedIDs, claim.VoucherID)
	}

	query := database.DB.Preload("Games").Preload("Categories")
	if len(claimedIDs) > 0 {
		query = query.Where("assigned_user_id = ? OR id IN ?", userID, claimedIDs)
	} else {
		query = query.Where("assigned_user_id = ?", userID)
	}
	var vouchers []models.Voucher
	if err := query.Order("id DESC").Find(&vouchers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil voucher Anda"})
		return
	}
	if len(vouchers) == 0 {
		c.JSON(http.StatusOK, gin.H{"data": []myVoucherResponse{}})
		return
	}

	voucherIDs := make([]uint, 0, len(vouchers))
	for _, voucher := range vouchers {
		voucherIDs = append(voucherIDs, voucher.ID)
	}

	var rewardRedemptions []models.RewardRedemption
	if err := database.DB.
		Where("user_id = ? AND issued_voucher_id IN ?", userID, voucherIDs).
		Find(&rewardRedemptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil voucher Anda"})
		return
	}
	rewardVoucherIDs := make(map[uint]bool, len(rewardRedemptions))
	for _, redemption := range rewardRedemptions {
		if redemption.IssuedVoucherID != nil {
			rewardVoucherIDs[*redemption.IssuedVoucherID] = true
		}
	}

	var redemptions []models.VoucherRedemption
	if err := database.DB.
		Where("user_id = ? AND voucher_id IN ? AND state IN ?", userID, voucherIDs,
			[]string{VoucherStateReserved, VoucherStateConsumed}).
		Find(&redemptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil voucher Anda"})
		return
	}
	usageByVoucher := make(map[uint]*myVoucherUsage)
	for _, redemption := range redemptions {
		usage := usageByVoucher[redemption.VoucherID]
		if usage == nil {
			usage = &myVoucherUsage{}
			usageByVoucher[redemption.VoucherID] = usage
		}
		switch redemption.State {
		case VoucherStateReserved:
			usage.reserved = true
			usage.active++
		case VoucherStateConsumed:
			usage.consumed = true
			usage.active++
		}
	}

	now := time.Now()
	result := make([]myVoucherResponse, 0, len(vouchers))
	for i := range vouchers {
		voucher := &vouchers[i]
		usage := usageByVoucher[voucher.ID]

		source := MyVoucherSourceAssigned
		if rewardVoucherIDs[voucher.ID] {
			source = MyVoucherSourceReward
		} else if _, ok := claimByVoucher[voucher.ID]; ok {
			source = MyVoucherSourceRedeemCode
		}

		status := MyVoucherStatusAvailable
		var activeUsage uint64
		if usage != nil {
			activeUsage = usage.active
		}
		switch {
		case usage != nil && usage.consumed:
			status = MyVoucherStatusUsed
		case usage != nil && usage.reserved:
			status = MyVoucherStatusReserved
		case !voucher.IsActive || (voucher.EndsAt != nil && now.After(*voucher.EndsAt)):
			status = MyVoucherStatusExpired
		default:
			status = MyVoucherStatusAvailable
		}

		isUsable := true
		unavailableReason := ""
		switch {
		case status == MyVoucherStatusUsed:
			isUsable = false
			unavailableReason = "Voucher sudah digunakan"
		case status == MyVoucherStatusReserved:
			isUsable = false
			unavailableReason = "Voucher sedang dipesan pada transaksi lain"
		case !voucher.IsActive:
			isUsable = false
			unavailableReason = "Voucher tidak aktif"
		case voucher.StartsAt != nil && now.Before(*voucher.StartsAt):
			isUsable = false
			unavailableReason = "Voucher belum berlaku"
		case voucher.EndsAt != nil && now.After(*voucher.EndsAt):
			isUsable = false
			unavailableReason = "Voucher telah kedaluwarsa"
		case !myVoucherDiscountConfigValid(voucher):
			isUsable = false
			unavailableReason = "Konfigurasi diskon voucher tidak valid"
		case voucher.AssignedUserID != nil && *voucher.AssignedUserID != userID:
			isUsable = false
			unavailableReason = "Voucher ini khusus untuk pengguna tertentu"
		case voucher.UsageQuota > 0 && voucher.UsedCount >= voucher.UsageQuota:
			isUsable = false
			unavailableReason = "Kuota voucher telah habis"
		case voucher.PerUserLimit > 0 && activeUsage >= voucher.PerUserLimit:
			isUsable = false
			unavailableReason = "Batas penggunaan voucher untuk akun Anda telah tercapai"
		}

		item := myVoucherResponse{
			ID:                voucher.ID,
			Code:              voucher.Code,
			DiscountType:      voucher.DiscountType,
			DiscountValue:     voucher.DiscountValue,
			MaxDiscountAmount: voucher.MaxDiscountAmount,
			MinimumSpend:      voucher.MinimumSpend,
			UsageQuota:        voucher.UsageQuota,
			UsedCount:         voucher.UsedCount,
			PerUserLimit:      voucher.PerUserLimit,
			StartsAt:          voucher.StartsAt,
			EndsAt:            voucher.EndsAt,
			IsActive:          voucher.IsActive,
			Scope:             voucher.Scope,
			Games:             voucher.Games,
			Categories:        voucher.Categories,
			Source:            source,
			Status:            status,
			IsUsable:          isUsable,
			UnavailableReason: unavailableReason,
		}
		if claim, ok := claimByVoucher[voucher.ID]; ok {
			claimedAt := claim.ClaimedAt
			item.ClaimedAt = &claimedAt
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}
