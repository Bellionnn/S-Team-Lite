package handlers

import (
	"fmt"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{}
}

// GetDashboardStats menampilkan ringkasan metrik untuk panel admin.
// Selain total lama (kontrak tetap), endpoint ini menghitung dari
// game_transactions yang sudah ada: distribusi status, seri pendapatan
// per periode (range), game terlaris dari item transaksi paid, dan alert
// pending kedaluwarsa. Tidak ada data dummy dan tidak ada tabel baru.
func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	rangeParam := c.DefaultQuery("range", "30d")
	now := time.Now()
	var start time.Time
	var bucketKeys []string
	switch rangeParam {
	case "7d", "30d", "90d":
		days := map[string]int{"7d": 7, "30d": 30, "90d": 90}[rangeParam]
		startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))
		start = startDay
		for i := 0; i < days; i++ {
			bucketKeys = append(bucketKeys, startDay.AddDate(0, 0, i).Format("2006-01-02"))
		}
	case "12m":
		firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		start = firstOfMonth.AddDate(0, -11, 0)
		for i := 0; i < 12; i++ {
			bucketKeys = append(bucketKeys, start.AddDate(0, i, 0).Format("2006-01"))
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"message": "Parameter range tidak valid"})
		return
	}
	monthly := rangeParam == "12m"

	var totalUsers int64
	var totalGames int64
	var totalTransactions int64
	var totalRevenue float64

	var recentTransactions []models.GameTransaction
	db := database.DB
	if db.Model(&models.User{}).Count(&totalUsers).Error != nil ||
		db.Model(&models.Game{}).Count(&totalGames).Error != nil ||
		db.Model(&models.GameTransaction{}).Count(&totalTransactions).Error != nil ||
		db.Model(&models.GameTransaction{}).Where("status = ?", "paid").
			Select("COALESCE(SUM(total_amount - refunded_amount), 0)").Scan(&totalRevenue).Error != nil ||
		db.Preload("User").Preload("Items").Order("created_at desc, id desc").Limit(5).Find(&recentTransactions).Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}

	// Distribusi status transaksi aktual.
	type statusCount struct {
		Status string
		Count  int64
	}
	var statusCounts []statusCount
	if err := db.Model(&models.GameTransaction{}).
		Select("status, COUNT(*) AS count").Group("status").Scan(&statusCounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	countsByStatus := map[string]int64{}
	statuses := make([]gin.H, 0, len(statusCounts))
	for _, row := range statusCounts {
		countsByStatus[row.Status] = row.Count
		statuses = append(statuses, gin.H{"status": row.Status, "count": row.Count})
	}

	// Seri pendapatan paid per hari/bulan sesuai range. Bucket dibuat
	// berurutan termasuk periode kosong agar grafik jujur (bukan dummy).
	type paidRow struct {
		CreatedAt time.Time
		Total     uint64
		Refunded  uint64
	}
	var paidRows []paidRow
	if err := db.Model(&models.GameTransaction{}).
		Select("created_at, total_amount AS total, refunded_amount AS refunded").
		Where("status = ? AND created_at >= ?", "paid", start).
		Find(&paidRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	bucketIndex := make(map[string]int, len(bucketKeys))
	for i, key := range bucketKeys {
		bucketIndex[key] = i
	}
	series := make([]gin.H, len(bucketKeys))
	for i, key := range bucketKeys {
		series[i] = gin.H{"period": key, "revenue": uint64(0), "transactions": int64(0)}
	}
	for _, row := range paidRows {
		key := row.CreatedAt.Format("2006-01-02")
		if monthly {
			key = row.CreatedAt.Format("2006-01")
		}
		idx, ok := bucketIndex[key]
		if !ok {
			continue
		}
		netRevenue := uint64(0)
		if row.Total > row.Refunded {
			netRevenue = row.Total - row.Refunded
		}
		series[idx]["revenue"] = series[idx]["revenue"].(uint64) + netRevenue
		series[idx]["transactions"] = series[idx]["transactions"].(int64) + 1
	}

	// Game terlaris dari item transaksi paid.
	type topSellingRow struct {
		GameID   uint
		GameName string
		Slug     string
		Cover    string
		Units    int64
		Revenue  uint64
	}
	var topRows []topSellingRow
	if err := db.Table("game_transaction_items AS item").
		Select("item.game_id AS game_id, item.game_name AS game_name, COALESCE(games.slug, '') AS slug, COALESCE(games.cover_image_url, '') AS cover, COALESCE(SUM(item.quantity), 0) AS units, COALESCE(SUM(item.subtotal), 0) AS revenue").
		Joins("JOIN game_transactions tx ON tx.id = item.game_transaction_id").
		Joins("LEFT JOIN games ON games.id = item.game_id").
		Joins("LEFT JOIN refund_requests rr ON rr.game_transaction_item_id = item.id AND rr.status = ?", "completed").
		Where("tx.status = ? AND rr.id IS NULL", "paid").
		Group("item.game_id, item.game_name, games.slug, games.cover_image_url").
		Order("units DESC, revenue DESC").
		Limit(5).
		Scan(&topRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	topSelling := make([]gin.H, 0, len(topRows))
	for _, row := range topRows {
		topSelling = append(topSelling, gin.H{
			"game_id": row.GameID, "game_name": row.GameName, "slug": row.Slug,
			"cover_image_url": row.Cover, "units_sold": row.Units, "revenue": row.Revenue,
		})
	}

	// Alert aktual: pending yang melewati deadline atau menunggu >24 jam.
	type pendingRow struct {
		CreatedAt       time.Time
		PaymentDeadline time.Time
	}
	var pendingRows []pendingRow
	if err := db.Model(&models.GameTransaction{}).
		Select("created_at, payment_deadline").
		Where("status = ?", "pending").
		Find(&pendingRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	var stalePending int64
	for _, row := range pendingRows {
		deadlinePassed := !row.PaymentDeadline.IsZero() && row.PaymentDeadline.Before(now)
		waitingTooLong := row.CreatedAt.Before(now.Add(-24 * time.Hour))
		if deadlinePassed || waitingTooLong {
			stalePending++
		}
	}
	alerts := make([]gin.H, 0, 2)
	if stalePending > 0 {
		alerts = append(alerts, gin.H{"type": "pending_stale", "count": stalePending})
	}
	if countsByStatus["failed"] > 0 {
		alerts = append(alerts, gin.H{"type": "failed_transactions", "count": countsByStatus["failed"]})
	}

	// Ringkasan metode pembayaran (Stage J): jumlah transaksi dan revenue
	// neto (paid dikurangi refund) per metode aktual di database.
	type paymentMethodRow struct {
		Method      string
		Count       int64
		PaidRevenue uint64
	}
	var paymentMethodRows []paymentMethodRow
	if err := db.Model(&models.GameTransaction{}).
		Select("payment_method AS method, COUNT(*) AS count, COALESCE(SUM(CASE WHEN status = ? THEN total_amount - refunded_amount ELSE 0 END), 0) AS paid_revenue", "paid").
		Group("payment_method").
		Scan(&paymentMethodRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	paymentMethods := make([]gin.H, 0, len(paymentMethodRows))
	for _, row := range paymentMethodRows {
		paymentMethods = append(paymentMethods, gin.H{
			"payment_method": row.Method, "count": row.Count, "paid_revenue": row.PaidRevenue,
		})
	}

	// Pembayaran manual menunggu verifikasi: pending yang sudah mengunggah bukti.
	var manualAwaiting int64
	if err := db.Model(&models.GameTransaction{}).
		Where("status = ? AND payment_proof <> ''", "pending").Count(&manualAwaiting).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}

	// Ringkasan refund dari pengajuan aktual + total nominal yang sudah kembali.
	refundSummary := gin.H{
		"submitted": int64(0), "under_review": int64(0), "approved": int64(0),
		"rejected": int64(0), "processing": int64(0), "completed": int64(0),
		"total_refunded_amount": uint64(0),
	}
	type refundStatusRow struct {
		Status string
		Count  int64
	}
	var refundRows []refundStatusRow
	if err := db.Model(&models.RefundRequest{}).
		Select("status, COUNT(*) AS count").Group("status").Scan(&refundRows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	for _, row := range refundRows {
		refundSummary[row.Status] = row.Count
	}
	var totalRefunded uint64
	if err := db.Model(&models.GameTransaction{}).
		Select("COALESCE(SUM(refunded_amount), 0)").Scan(&totalRefunded).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memuat statistik game"})
		return
	}
	refundSummary["total_refunded_amount"] = totalRefunded

	// Pertahankan kontrak respons dashboard yang sudah dipakai frontend.
	recent := make([]gin.H, 0, len(recentTransactions))
	for _, order := range recentTransactions {
		name, phone := "-", "-"
		if order.User != nil {
			name, phone = order.User.Name, order.User.Phone
		}
		gameNames := make([]string, 0, len(order.Items))
		for _, item := range order.Items {
			gameNames = append(gameNames, item.GameName)
		}
		recent = append(recent, gin.H{
			"id": order.ID, "invoice_number": order.InvoiceNumber,
			"customer_name": name, "customer_phone": phone,
			"payment_method": order.PaymentMethod, "grand_total": order.TotalAmount,
			"status": order.Status, "created_at": order.CreatedAt,
			"game_name": strings.Join(gameNames, ", "),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"stats": gin.H{
			"total_users":             totalUsers,
			"total_products":          totalGames,
			"total_transactions":      totalTransactions,
			"total_revenue":           totalRevenue,
			"successful_transactions": countsByStatus["paid"],
			"pending_transactions":    countsByStatus["pending"],
			"failed_transactions":     countsByStatus["failed"],
			"cancelled_transactions":  countsByStatus["cancelled"],
			"refunded_transactions":   countsByStatus["refunded"],
			"expired_transactions":    countsByStatus["expired"],
		},
		"recent_transactions":          recent,
		"range":                        rangeParam,
		"revenue_series":               series,
		"transaction_statuses":         statuses,
		"top_selling_games":            topSelling,
		"system_alerts":                alerts,
		"payment_method_summary":       paymentMethods,
		"manual_awaiting_verification": manualAwaiting,
		"refund_summary":               refundSummary,
	})
}

// GetAllTransactions mengambil seluruh transaksi pelanggan untuk admin
func (h *AdminHandler) GetAllTransactions(c *gin.Context) {
	// Membaca filter status dari permintaan halaman admin
	status := c.Query("status")

	// Membaca kata kunci pencarian invoice atau pelanggan
	search := strings.ToLower(strings.TrimSpace(c.Query("q")))

	// Menyiapkan tempat untuk menampung transaksi game dari database
	var gameTransactions []models.GameTransaction

	// Menyiapkan query transaksi game beserta data pengguna dan item game
	gameQuery := database.DB.
		Preload("User").
		Preload("Items").
		Order("created_at DESC")

	// Memfilter transaksi berdasarkan status yang dipilih admin
	if status != "" && status != "all" {
		gameQuery = gameQuery.Where("status = ?", status)
	}

	// Mengambil transaksi game dari database
	if err := gameQuery.Find(&gameTransactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil transaksi game"})
		return
	}

	// Menyiapkan daftar hasil yang akan dikirim ke halaman admin
	results := make([]gin.H, 0, len(gameTransactions))

	// Memproses setiap transaksi game agar sesuai dengan format halaman admin
	for _, transaction := range gameTransactions {
		// Menyiapkan nama dan email pelanggan
		customerName := ""
		customerEmail := ""

		// Mengambil identitas pelanggan jika data pengguna tersedia
		if transaction.User != nil {
			customerName = transaction.User.Name
			customerEmail = transaction.User.Email
		}

		// Memeriksa apakah invoice atau identitas pelanggan cocok dengan pencarian
		if search != "" &&
			!strings.Contains(strings.ToLower(transaction.InvoiceNumber), search) &&
			!strings.Contains(strings.ToLower(customerName), search) &&
			!strings.Contains(strings.ToLower(customerEmail), search) {
			continue
		}

		// Menyiapkan daftar item game dalam transaksi
		items := make([]gin.H, 0, len(transaction.Items))

		// Mengubah setiap item game ke format yang dibaca halaman admin
		for _, game := range transaction.Items {
			items = append(items, gin.H{
				"id":            game.ID,
				"game_name":     game.GameName,
				"product_name":  game.GameName,
				"game_price":    game.GamePrice,
				"product_price": game.GamePrice,
				"quantity":      game.Quantity,
				"subtotal":      game.Subtotal,
			})
		}

		// Menambahkan transaksi game ke daftar hasil
		results = append(results, gin.H{
			"id":                  transaction.ID,
			"transaction_type":    "game",
			"invoice_number":      transaction.InvoiceNumber,
			"customer_name":       customerName,
			"customer_email":      customerEmail,
			"customer_phone":      "",
			"payment_method":      transaction.PaymentMethod,
			"shipping_address":    "",
			"shipping_method":     "",
			"shipping_cost":       0,
			"grand_total":         transaction.TotalAmount,
			"total_amount":        transaction.TotalAmount,
			"total_product_price": transaction.TotalAmount,
			"status":              transaction.Status,
			"notes":               transaction.Notes,
			"payment_deadline":    transaction.PaymentDeadline,
			"payment_proof":       transaction.PaymentProof,
			"items":               items,
			"created_at":          transaction.CreatedAt,
		})
	}

	// Mengirim daftar transaksi game ke halaman admin
	c.JSON(http.StatusOK, gin.H{"data": results})
}

type UpdateStatusInput struct {
	Status string `json:"status" binding:"required"` // pending, processing, shipped, completed, cancelled
}

var validPhysicalTransactionStatuses = map[string]bool{
	"pending":    true,
	"processing": true,
	"shipped":    true,
	"completed":  true,
	"cancelled":  true,
}

var validPhysicalTransition = map[string][]string{
	"pending":    {"processing", "cancelled"},
	"processing": {"shipped", "cancelled"},
	"shipped":    {"completed", "cancelled"},
	"completed":  {},
	"cancelled":  {},
}

// UpdateTransactionStatus memperbarui status suatu transaksi oleh admin
func (h *AdminHandler) UpdateTransactionStatus(c *gin.Context) {
	id := c.Param("id")

	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi tidak ditemukan"})
		return
	}

	var input UpdateStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status transaksi wajib diisi"})
		return
	}

	input.Status = strings.TrimSpace(input.Status)
	if !validPhysicalTransactionStatuses[input.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak dikenal"})
		return
	}

	if input.Status != transaction.Status {
		allowed, ok := validPhysicalTransition[transaction.Status]
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Status transaksi saat ini tidak diketahui"})
			return
		}
		allowedTo := false
		for _, s := range allowed {
			if s == input.Status {
				allowedTo = true
				break
			}
		}
		if !allowedTo {
			c.JSON(http.StatusConflict, gin.H{"error": fmt.Sprintf("Transisi status %s ke %s tidak diizinkan", transaction.Status, input.Status)})
			return
		}
	}

	transaction.Status = input.Status
	if err := database.DB.Save(&transaction).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status transaksi berhasil diperbarui",
		"data":    transaction,
	})
}

// GetAllUsers menampilkan daftar seluruh pengguna yang terdaftar
func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	var users []models.User
	query := database.DB.Order("id desc")

	if search := c.Query("q"); search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("name LIKE ? OR email LIKE ?", searchTerm, searchTerm)
	}

	if err := query.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar pengguna"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": users})
}
