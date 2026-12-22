package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

type AdminGameTransactionHandler struct{}

func NewAdminGameTransactionHandler() *AdminGameTransactionHandler {
	return &AdminGameTransactionHandler{}
}

func (h *AdminGameTransactionHandler) GetAllGameOrders(c *gin.Context) {
    var transactions []models.GameTransaction

    query := database.DB.
        Preload("User").
        Preload("Items").
        Order("created_at DESC")

    if status := c.Query("status"); status != "" {
        query = query.Where("status = ?", status)
    }

    if err := query.Find(&transactions).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil transaksi game"})
        return
    }

    userIDs := make([]uint, 0)
    gameIDs := make([]uint, 0)
    seenUsers := make(map[uint]bool)
    seenGames := make(map[uint]bool)

    for _, transaction := range transactions {
        for _, item := range transaction.Items {
            if !seenUsers[transaction.UserID] {
                userIDs = append(userIDs, transaction.UserID)
                seenUsers[transaction.UserID] = true
            }
            if !seenGames[item.GameID] {
                gameIDs = append(gameIDs, item.GameID)
                seenGames[item.GameID] = true
            }
        }
    }

    owned := make(map[[2]uint]bool)
    if len(userIDs) > 0 && len(gameIDs) > 0 {
        var libraryItems []models.GameLibrary
        if err := database.DB.
            Select("user_id", "game_id").
            Where("user_id IN ? AND game_id IN ?", userIDs, gameIDs).
            Find(&libraryItems).Error; err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memeriksa kepemilikan Game Library"})
            return
        }

        for _, libraryItem := range libraryItems {
            owned[[2]uint{libraryItem.UserID, libraryItem.GameID}] = true
        }
    }

    for i := range transactions {
        for j := range transactions[i].Items {
            key := [2]uint{transactions[i].UserID, transactions[i].Items[j].GameID}
            transactions[i].Items[j].LibraryOwned = owned[key]
        }
    }

    c.JSON(http.StatusOK, gin.H{"data": transactions})
}
// UpdateStatus memperbarui status transaksi melalui transisi resmi saja:
// pending -> paid (konfirmasi bukti pembayaran oleh admin), cancelled,
// atau failed. Status refunded hanya melalui penyelesaian workflow refund
// dan expired hanya oleh sistem; keduanya ditolak dari endpoint ini.
func (h *AdminGameTransactionHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "ID transaksi tidak valid"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status transaksi wajib diisi"})
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if len([]rune(input.Reason)) > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Alasan maksimal 1000 karakter"})
		return
	}
	if input.Status == StatusFailed && input.Reason == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Alasan penolakan pembayaran wajib diisi"})
		return
	}

	if !isKnownTransactionStatus(input.Status) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status tidak dikenal"})
		return
	}
	if input.Status == StatusRefunded {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status refunded hanya dapat berubah melalui penyelesaian pengajuan refund"})
		return
	}
	if input.Status == StatusExpired {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Status expired hanya diubah oleh sistem setelah payment deadline berakhir"})
		return
	}

	adminID := c.MustGet("userID").(uint)

	tx := database.DB.Begin()
	if tx.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memulai pembaruan transaksi"})
		return
	}
	defer tx.Rollback()

	var transaction models.GameTransaction
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaksi game tidak ditemukan"})
		return
	}

	// Idempotent: paid -> paid memastikan library tetap terisi tanpa
	// mengubah histori; pending -> pending tidak melakukan apa pun.
	if transaction.Status == input.Status {
		if input.Status == StatusPaid {
			for _, item := range transaction.Items {
				libraryItem := models.GameLibrary{
					UserID: transaction.UserID,
					GameID: item.GameID,
				}
				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&libraryItem).Error; err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke Library"})
					return
				}
			}
			if err := consumeVoucherRedemption(tx, transaction.ID); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengonsumsi voucher"})
				return
			}
		}
		if err := tx.Commit().Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan perubahan transaksi"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": "Status transaksi game berhasil diperbarui",
			"data":    transaction,
		})
		return
	}

	if !validTransactionTransition(transaction.Status, input.Status) {
		c.JSON(http.StatusConflict, gin.H{
			"message": "Transisi status " + transaction.Status + " ke " + input.Status + " tidak diizinkan",
		})
		return
	}

	if transaction.Status == StatusPending && input.Status == StatusPaid && time.Now().After(transaction.PaymentDeadline) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Batas waktu pembayaran telah berakhir; transaksi harus kedaluwarsa terlebih dahulu"})
		return
	}

	if transaction.Status == StatusPending && input.Status == StatusPaid && strings.TrimSpace(transaction.PaymentProof) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Bukti pembayaran belum diunggah; admin tidak dapat mengonfirmasi pembayaran tanpa bukti"})
		return
	}
	if transaction.Status == StatusPending && input.Status == StatusPaid {
		if _, ok := resolveProofPath(transaction.PaymentProof); !ok {
			c.JSON(http.StatusBadRequest, gin.H{"message": "File bukti pembayaran tidak ditemukan atau tidak valid; konfirmasi ditolak"})
			return
		}
	}

	source := "admin_update"
	if input.Status == StatusPaid {
		source = "admin_payment_confirmed"
	}
	if err := transitionTransactionStatus(tx, &transaction, input.Status, source, adminID, input.Reason); err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
		return
	}
	if input.Status == StatusPaid {
		if err := consumeVoucherRedemption(tx, transaction.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengonsumsi voucher"})
			return
		}
		if err := earnPointsForTransaction(tx, &transaction); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memberikan poin reward"})
			return
		}
	} else if input.Status == StatusFailed || input.Status == StatusCancelled {
		if err := releaseVoucherRedemption(tx, transaction.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal melepaskan reservasi voucher"})
			return
		}
	}

	if input.Status == StatusPaid {
		for _, item := range transaction.Items {
			libraryItem := models.GameLibrary{
				UserID: transaction.UserID,
				GameID: item.GameID,
			}

			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&libraryItem).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menambahkan game ke Library"})
				return
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan perubahan transaksi"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status transaksi game berhasil diperbarui",
		"data":    transaction,
	})
}
