package handlers

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TestCalculateEarnedPoints tests the point calculation formula
func TestCalculateEarnedPoints(t *testing.T) {
	tests := []struct {
		name      string
		netAmount uint64
		envNum    string
		envDen    string
		expected  uint64
	}{
		{
			name:      "default rate 1 point per 10000",
			netAmount: 10000,
			envNum:    "",
			envDen:    "",
			expected:  1,
		},
		{
			name:      "default rate 15000 -> 1 point (floor)",
			netAmount: 15000,
			envNum:    "",
			envDen:    "",
			expected:  1,
		},
		{
			name:      "default rate 100000 -> 10 points",
			netAmount: 100000,
			envNum:    "",
			envDen:    "",
			expected:  10,
		},
		{
			name:      "zero amount -> 0 points",
			netAmount: 0,
			envNum:    "",
			envDen:    "",
			expected:  0,
		},
		{
			name:      "custom rate 5 points per 10000",
			netAmount: 10000,
			envNum:    "5",
			envDen:    "10000",
			expected:  5,
		},
		{
			name:      "custom rate 1 point per 5000",
			netAmount: 15000,
			envNum:    "1",
			envDen:    "5000",
			expected:  3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.envNum != "" {
				originalNum := getEnv("REWARD_EARNING_NUMERATOR")
				originalDen := getEnv("REWARD_EARNING_DENOMINATOR")
				setEnv("REWARD_EARNING_NUMERATOR", tc.envNum)
				setEnv("REWARD_EARNING_DENOMINATOR", tc.envDen)
				defer func() {
					setEnv("REWARD_EARNING_NUMERATOR", originalNum)
					setEnv("REWARD_EARNING_DENOMINATOR", originalDen)
				}()
			}

			result := calculateEarnedPoints(tc.netAmount)
			if result != tc.expected {
				t.Errorf("calculateEarnedPoints(%d) = %d, want %d", tc.netAmount, result, tc.expected)
			}
		})
	}
}

// TestEarnPointsForTransaction tests point earning on paid transactions
func TestEarnPointsForTransaction(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	// Create user
	user := &models.User{
		Name:  "Test User",
		Email: "test_earn_" + time.Now().Format("20060102150405") + "@example.com",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	tests := []struct {
		name         string
		transaction  *models.GameTransaction
		expectPoints uint64
		expectError  bool
	}{
		{
			name: "paid transaction earns points",
			transaction: &models.GameTransaction{
				UserID:        user.ID,
				InvoiceNumber: "TEST-INV-001",
				PaymentMethod: "simulated_card",
				TotalAmount:   100000, // 10 points at default rate
				Status:        "paid",
			},
			expectPoints: 10,
			expectError:  false,
		},
		{
			name: "zero-total transaction earns no points",
			transaction: &models.GameTransaction{
				UserID:        user.ID,
				InvoiceNumber: "TEST-INV-002",
				PaymentMethod: "simulated_card",
				TotalAmount:   0,
				Status:        "paid",
			},
			expectPoints: 0,
			expectError:  false,
		},
		{
			name: "pending transaction earns no points",
			transaction: &models.GameTransaction{
				UserID:        user.ID,
				InvoiceNumber: "TEST-INV-003",
				PaymentMethod: "simulated_card",
				TotalAmount:   100000,
				Status:        "pending",
			},
			expectPoints: 0,
			expectError:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := db.Begin()
			if err := tx.Create(tc.transaction).Error; err != nil {
				t.Fatalf("Failed to create transaction: %v", err)
			}

			err := earnPointsForTransaction(tx, tc.transaction)
			if tc.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				}
				tx.Rollback()
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				tx.Rollback()
				return
			}

			// Check account balance
			var account models.RewardPointAccount
			if err := tx.Where("user_id = ?", user.ID).First(&account).Error; err != nil {
				t.Errorf("Failed to get account: %v", err)
				tx.Rollback()
				return
			}
			if account.Balance != tc.expectPoints {
				t.Errorf("Balance = %d, want %d", account.Balance, tc.expectPoints)
			}
			if account.LifetimeEarned != tc.expectPoints {
				t.Errorf("LifetimeEarned = %d, want %d", account.LifetimeEarned, tc.expectPoints)
			}

			// Check ledger
			var ledgers []models.RewardPointLedger
			tx.Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeEarnPurchase).Find(&ledgers)
			if tc.expectPoints > 0 {
				if len(ledgers) != 1 {
					t.Errorf("Expected 1 ledger entry, got %d", len(ledgers))
				} else if ledgers[0].Amount != int64(tc.expectPoints) {
					t.Errorf("Ledger amount = %d, want %d", ledgers[0].Amount, tc.expectPoints)
				}
			} else {
				if len(ledgers) != 0 {
					t.Errorf("Expected 0 ledger entries for zero points, got %d", len(ledgers))
				}
			}

			tx.Commit()
		})
	}
}

// TestEarnPointsIdempotency tests that earning points twice for same transaction doesn't duplicate
func TestEarnPointsIdempotency(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_idem_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	transaction := &models.GameTransaction{
		UserID:        user.ID,
		InvoiceNumber: "TEST-INV-IDEMPOTENT",
		PaymentMethod: "simulated_card",
		TotalAmount:   50000, // 5 points
		Status:        "paid",
	}
	db.Create(transaction)

	// First earning
	tx1 := db.Begin()
	err := earnPointsForTransaction(tx1, transaction)
	if err != nil {
		t.Fatalf("First earn failed: %v", err)
	}
	tx1.Commit()

	// Second earning (should be no-op)
	tx2 := db.Begin()
	err = earnPointsForTransaction(tx2, transaction)
	if err != nil {
		t.Fatalf("Second earn failed: %v", err)
	}
	tx2.Commit()

	// Check balance is still 5, not 10
	var account models.RewardPointAccount
	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 5 {
		t.Errorf("Balance after idempotent earn = %d, want 5", account.Balance)
	}

	// Check only one ledger entry
	var count int64
	db.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ? AND reference_type = ? AND reference_id = ?",
			user.ID, models.LedgerTypeEarnPurchase, "game_transaction", transaction.ID).
		Count(&count)
	if count != 1 {
		t.Errorf("Ledger count = %d, want 1", count)
	}
}

// TestClawbackPointsForRefund tests point clawback on refund
func TestClawbackPointsForRefund(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_clawback_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	// Create a paid transaction that earned points
	order := &models.GameTransaction{
		UserID:         user.ID,
		InvoiceNumber:  "TEST-INV-CLAWBACK",
		PaymentMethod:  "simulated_card",
		TotalAmount:    100000, // 10 points earned
		Status:         "paid",
		RefundedAmount: 0,
	}
	db.Create(order)

	// First earn points
	txEarn := db.Begin()
	earnPointsForTransaction(txEarn, order)
	txEarn.Commit()

	// Verify balance is 10
	var account models.RewardPointAccount
	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 10 {
		t.Fatalf("Pre-refund balance = %d, want 10", account.Balance)
	}

	// Create refund request for partial refund (50000 = 50% of 100000)
	refundReq := &models.RefundRequest{
		UserID:                user.ID,
		GameTransactionID:     order.ID,
		GameTransactionItemID: 1, // dummy
		InvoiceNumber:         order.InvoiceNumber,
		RefundAmount:          50000, // half
		Status:                "completed",
	}
	db.Create(refundReq)

	tests := []struct {
		name             string
		refundAmount     uint64
		originalAmount   uint64
		originalPoints   uint64
		expectedClawback uint64
		expectedBalance  uint64
	}{
		{
			name:             "partial refund 50% -> 5 points clawback",
			refundAmount:     50000,
			originalAmount:   100000,
			originalPoints:   10,
			expectedClawback: 5,
			expectedBalance:  5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Reset for each test
			db.Where("user_id = ?", user.ID).Delete(&models.RewardPointAccount{})
			db.Where("user_id = ?", user.ID).Delete(&models.RewardPointLedger{})
			db.Where("id = ?", refundReq.ID).Delete(&models.RefundRequest{})

			refundReq.RefundAmount = tc.refundAmount
			db.Create(refundReq)

			tx := db.Begin()
			err := clawbackPointsForRefund(tx, refundReq, order)
			if err != nil {
				t.Errorf("Clawback failed: %v", err)
				tx.Rollback()
				return
			}
			tx.Commit()

			db.Where("user_id = ?", user.ID).First(&account)
			if account.Balance != tc.expectedBalance {
				t.Errorf("Balance after clawback = %d, want %d", account.Balance, tc.expectedBalance)
			}

			// Check ledger entry
			var ledgers []models.RewardPointLedger
			db.Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeRefundClawback).Find(&ledgers)
			if len(ledgers) != 1 {
				t.Errorf("Expected 1 clawback ledger, got %d", len(ledgers))
			} else if ledgers[0].Amount != -int64(tc.expectedClawback) {
				t.Errorf("Clawback ledger amount = %d, want %d", ledgers[0].Amount, -int64(tc.expectedClawback))
			}
		})
	}
}

// TestClawbackIdempotency tests that clawback doesn't run twice for same refund
func TestClawbackIdempotency(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_clawback_idem_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	order := &models.GameTransaction{
		UserID:        user.ID,
		InvoiceNumber: "TEST-INV-CLAWBACK-2",
		PaymentMethod: "simulated_card",
		TotalAmount:   100000,
		Status:        "paid",
	}
	db.Create(order)

	txEarn := db.Begin()
	earnPointsForTransaction(txEarn, order)
	txEarn.Commit()

	refundReq := &models.RefundRequest{
		UserID:            user.ID,
		GameTransactionID: order.ID,
		InvoiceNumber:     order.InvoiceNumber,
		RefundAmount:      100000,
		Status:            "completed",
	}
	db.Create(refundReq)

	// First clawback
	tx1 := db.Begin()
	clawbackPointsForRefund(tx1, refundReq, order)
	tx1.Commit()

	// Second clawback (should be no-op)
	tx2 := db.Begin()
	clawbackPointsForRefund(tx2, refundReq, order)
	tx2.Commit()

	var account models.RewardPointAccount
	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 0 {
		t.Errorf("Balance after double clawback = %d, want 0", account.Balance)
	}

	var count int64
	db.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ? AND reference_type = ? AND reference_id = ?",
			user.ID, models.LedgerTypeRefundClawback, "refund_request", refundReq.ID).
		Count(&count)
	if count != 1 {
		t.Errorf("Clawback ledger count = %d, want 1", count)
	}
}

// TestClawbackInsufficientBalance tests clawback when balance < clawback amount
func TestClawbackInsufficientBalance(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_clawback_insuff_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	order := &models.GameTransaction{
		UserID:        user.ID,
		InvoiceNumber: "TEST-INV-CLAWBACK-3",
		PaymentMethod: "simulated_card",
		TotalAmount:   100000, // 10 points
		Status:        "paid",
	}
	db.Create(order)

	txEarn := db.Begin()
	earnPointsForTransaction(txEarn, order)
	txEarn.Commit()

	// User redeems 8 points, leaving 2 balance
	txRedeem := db.Begin()
	account, _ := getOrCreatePointAccount(txRedeem, user.ID)
	account.Balance = 2
	account.LifetimeRedeemed = 8
	txRedeem.Save(account)
	addLedgerEntry(txRedeem, user.ID, -8, models.LedgerTypeRedeemDebit, "reward_item", 1, "Redeem", 2)
	txRedeem.Commit()

	// Now full refund of 100000 -> 10 points clawback, but only 2 available
	refundReq := &models.RefundRequest{
		UserID:            user.ID,
		GameTransactionID: order.ID,
		InvoiceNumber:     order.InvoiceNumber,
		RefundAmount:      100000,
		Status:            "completed",
	}
	db.Create(refundReq)

	tx := db.Begin()
	err := clawbackPointsForRefund(tx, refundReq, order)
	if err != nil {
		t.Errorf("Clawback failed: %v", err)
		tx.Rollback()
		return
	}
	tx.Commit()

	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 0 {
		t.Errorf("Balance = %d, want 0 (not negative)", account.Balance)
	}

	var ledgers []models.RewardPointLedger
	db.Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeRefundClawback).Find(&ledgers)
	if len(ledgers) == 1 {
		// Should clawback only 2 points (available balance)
		if ledgers[0].Amount != -2 {
			t.Errorf("Clawback amount = %d, want -2", ledgers[0].Amount)
		}
	}
}

// TestClawbackCumulativePartialRefunds tests that partial refunds correctly accumulate clawback
// avoiding floor division loss. Example: 2 points from Rp3, refunds of Rp1+Rp1+Rp1 should clawback 2.
func TestClawbackCumulativePartialRefunds(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_cumulative_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	// Custom earning rate: 1 point per 1.5 Rp (so Rp3 = 2 points)
	// We'll use the default rate but adjust amounts
	// Default is 1 point per 10000, so let's use 30000 total = 3 points, refunds of 10000 each
	// But to match the exact example: 2 points from Rp3
	// Let's use a custom rate via env
	originalNum := getEnv("REWARD_EARNING_NUMERATOR")
	originalDen := getEnv("REWARD_EARNING_DENOMINATOR")
	setEnv("REWARD_EARNING_NUMERATOR", "2")
	setEnv("REWARD_EARNING_DENOMINATOR", "3")
	defer func() {
		setEnv("REWARD_EARNING_NUMERATOR", originalNum)
		setEnv("REWARD_EARNING_DENOMINATOR", originalDen)
	}()

	order := &models.GameTransaction{
		UserID:         user.ID,
		InvoiceNumber:  "TEST-INV-CUMULATIVE",
		PaymentMethod:  "simulated_card",
		TotalAmount:    3, // 2 points at 2/3 rate
		Status:         "paid",
		RefundedAmount: 0,
	}
	db.Create(order)

	// First earn points
	txEarn := db.Begin()
	earnPointsForTransaction(txEarn, order)
	txEarn.Commit()

	// Verify balance is 2
	var account models.RewardPointAccount
	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 2 {
		t.Fatalf("Pre-refund balance = %d, want 2", account.Balance)
	}

	// Three partial refunds of 1 each
	refundAmounts := []uint64{1, 1, 1}
	expectedBalances := []uint64{1, 0, 0} // After 1st: 1 left, after 2nd: 0, after 3rd: 0

	for i, amt := range refundAmounts {
		refundReq := &models.RefundRequest{
			UserID:            user.ID,
			GameTransactionID: order.ID,
			InvoiceNumber:     order.InvoiceNumber,
			RefundAmount:      amt,
			Status:            "completed",
		}
		db.Create(refundReq)

		// Update order's RefundedAmount (simulating what refund handler does)
		order.RefundedAmount += amt
		if order.RefundedAmount > order.TotalAmount {
			order.RefundedAmount = order.TotalAmount
		}
		db.Save(order)

		tx := db.Begin()
		err := clawbackPointsForRefund(tx, refundReq, order)
		if err != nil {
			t.Errorf("Clawback %d failed: %v", i+1, err)
			tx.Rollback()
			return
		}
		tx.Commit()

		db.Where("user_id = ?", user.ID).First(&account)
		if account.Balance != expectedBalances[i] {
			t.Errorf("After refund %d: balance = %d, want %d", i+1, account.Balance, expectedBalances[i])
		}
	}

	// Total clawback should be 2 points (all earned points)
	var ledgerSum int64
	db.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeRefundClawback).
		Select("COALESCE(SUM(ABS(amount)), 0)").
		Scan(&ledgerSum)
	if ledgerSum != 2 {
		t.Errorf("Total clawback = %d, want 2", ledgerSum)
	}

	// Should have 3 ledger entries (one per refund)
	var ledgerCount int64
	db.Model(&models.RewardPointLedger{}).
		Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeRefundClawback).
		Count(&ledgerCount)
	if ledgerCount != 3 {
		t.Errorf("Ledger entry count = %d, want 3", ledgerCount)
	}
}

// TestRedeemReward tests reward redemption
func TestRedeemReward(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_redeem_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	// Give user some points
	txPoints := db.Begin()
	account, _ := getOrCreatePointAccount(txPoints, user.ID)
	account.Balance = 1000
	account.LifetimeEarned = 1000
	txPoints.Save(account)
	addLedgerEntry(txPoints, user.ID, 1000, models.LedgerTypeEarnPurchase, "game_transaction", 1, "Earn", 1000)
	txPoints.Commit()

	// Create reward item (voucher)
	item := &models.RewardItem{
		Name:       "Test Voucher",
		RewardType: models.RewardTypeVoucher,
		PointsCost: 500,
		Stock:      10,
		IsActive:   true,
		Metadata:   `{"discount_type": "nominal", "discount_value": 50000, "validity_days": 30}`,
	}
	db.Create(item)

	// Redeem
	idempotencyKey := "test-redeem-" + time.Now().Format("20060102150405")

	tx := db.Begin()
	err := redeemRewardTx(tx, user.ID, item.ID, idempotencyKey)
	if err != nil {
		t.Errorf("Redeem failed: %v", err)
		tx.Rollback()
		return
	}
	tx.Commit()

	// Check balance
	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 500 {
		t.Errorf("Balance after redeem = %d, want 500", account.Balance)
	}

	// Check redemption record
	var redemption models.RewardRedemption
	db.Where("idempotency_key = ?", idempotencyKey).First(&redemption)
	if redemption.ID == 0 {
		t.Error("Redemption not created")
	}
	if redemption.PointsSpent != 500 {
		t.Errorf("Redemption points = %d, want 500", redemption.PointsSpent)
	}
	if redemption.IssuedVoucherID == nil {
		t.Error("Voucher not issued for voucher reward")
	}

	// Check ledger
	var ledgers []models.RewardPointLedger
	db.Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeRedeemDebit).Find(&ledgers)
	if len(ledgers) != 1 {
		t.Errorf("Expected 1 redeem ledger, got %d", len(ledgers))
	}
}

// TestRedeemRewardIdempotency tests idempotent redemption
func TestRedeemRewardIdempotency(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_redeem_idem_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	txPoints := db.Begin()
	account, _ := getOrCreatePointAccount(txPoints, user.ID)
	account.Balance = 1000
	txPoints.Save(account)
	txPoints.Commit()

	item := &models.RewardItem{
		Name:       "Test Badge",
		RewardType: models.RewardTypeBadge,
		PointsCost: 100,
		Stock:      0, // unlimited
		IsActive:   true,
	}
	db.Create(item)

	idempotencyKey := "test-redeem-idem-" + time.Now().Format("20060102150405")

	// First redemption
	tx1 := db.Begin()
	err := redeemRewardTx(tx1, user.ID, item.ID, idempotencyKey)
	if err != nil {
		t.Fatalf("First redeem failed: %v", err)
	}
	tx1.Commit()

	// Second redemption with same key (should return existing)
	tx2 := db.Begin()
	err = redeemRewardTx(tx2, user.ID, item.ID, idempotencyKey)
	if err != nil {
		t.Fatalf("Second redeem failed: %v", err)
	}
	tx2.Commit()

	// Balance should only be deducted once
	db.Where("user_id = ?", user.ID).First(&account)
	if account.Balance != 900 {
		t.Errorf("Balance = %d, want 900", account.Balance)
	}

	// Only one redemption record
	var count int64
	db.Model(&models.RewardRedemption{}).Where("idempotency_key = ?", idempotencyKey).Count(&count)
	if count != 1 {
		t.Errorf("Redemption count = %d, want 1", count)
	}
}

// TestRedeemInsufficientPoints tests redemption with insufficient balance
func TestRedeemInsufficientPoints(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_redeem_insuff_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	txPoints := db.Begin()
	account, _ := getOrCreatePointAccount(txPoints, user.ID)
	account.Balance = 50
	txPoints.Save(account)
	txPoints.Commit()

	item := &models.RewardItem{
		Name:       "Expensive Reward",
		RewardType: models.RewardTypeVoucher,
		PointsCost: 100,
		Stock:      10,
		IsActive:   true,
	}
	db.Create(item)

	tx := db.Begin()
	err := redeemRewardTx(tx, user.ID, item.ID, "test-key")
	if err == nil {
		t.Error("Expected error for insufficient points")
	}
	tx.Rollback()
}

// TestRedeemStockLimit tests redemption respects stock limit
func TestRedeemStockLimit(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user1 := &models.User{Name: "User1", Email: "stock1_" + time.Now().Format("20060102150405") + "@example.com"}
	user2 := &models.User{Name: "User2", Email: "stock2_" + time.Now().Format("20060102150405") + "@example.com"}
	db.Create(user1)
	db.Create(user2)

	for _, u := range []*models.User{user1, user2} {
		tx := db.Begin()
		acc, _ := getOrCreatePointAccount(tx, u.ID)
		acc.Balance = 1000
		tx.Save(acc)
		tx.Commit()
	}

	item := &models.RewardItem{
		Name:       "Limited Reward",
		RewardType: models.RewardTypeVoucher,
		PointsCost: 100,
		Stock:      1, // only 1 available
		IsActive:   true,
	}
	db.Create(item)

	// First user redeems
	tx1 := db.Begin()
	redeemRewardTx(tx1, user1.ID, item.ID, "key1")
	tx1.Commit()

	// Second user tries to redeem (should fail due to stock)
	tx2 := db.Begin()
	err := redeemRewardTx(tx2, user2.ID, item.ID, "key2")
	if err == nil {
		t.Error("Expected error for stock exhaustion")
	}
	tx2.Rollback()
}

// TestAdminAdjustPoints tests admin point adjustment
func TestAdminAdjustPoints(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(db)

	user := &models.User{
		Name:  "Test User",
		Email: "test_adjust_" + time.Now().Format("20060102150405") + "@example.com",
	}
	db.Create(user)

	admin := &models.User{
		Name:  "Admin",
		Email: "admin_" + time.Now().Format("20060102150405") + "@example.com",
		Role:  "admin",
	}
	db.Create(admin)

	tests := []struct {
		name            string
		initialBalance  uint64
		adjustment      int64
		expectedBalance uint64
		expectError     bool
	}{
		{
			name:            "add points",
			initialBalance:  100,
			adjustment:      50,
			expectedBalance: 150,
			expectError:     false,
		},
		{
			name:            "deduct points",
			initialBalance:  100,
			adjustment:      -30,
			expectedBalance: 70,
			expectError:     false,
		},
		{
			name:            "deduct more than balance -> error",
			initialBalance:  50,
			adjustment:      -100,
			expectedBalance: 50, // unchanged
			expectError:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Reset
			db.Where("user_id = ?", user.ID).Delete(&models.RewardPointAccount{})
			db.Where("user_id = ?", user.ID).Delete(&models.RewardPointLedger{})

			txInit := db.Begin()
			account, _ := getOrCreatePointAccount(txInit, user.ID)
			account.Balance = tc.initialBalance
			account.LifetimeEarned = tc.initialBalance
			txInit.Save(account)
			if tc.initialBalance > 0 {
				addLedgerEntry(txInit, user.ID, int64(tc.initialBalance), models.LedgerTypeEarnPurchase, "game_transaction", 1, "Init", tc.initialBalance)
			}
			txInit.Commit()

			tx := db.Begin()
			err := adminAdjustPointsTx(tx, admin.ID, user.ID, tc.adjustment, "Test adjustment", "", 0)
			if tc.expectError {
				if err == nil {
					t.Error("Expected error for negative balance")
				}
				tx.Rollback()
				return
			}
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				tx.Rollback()
				return
			}
			tx.Commit()

			db.Where("user_id = ?", user.ID).First(&account)
			if account.Balance != tc.expectedBalance {
				t.Errorf("Balance = %d, want %d", account.Balance, tc.expectedBalance)
			}

			// Check admin_adjustment ledger
			var ledgers []models.RewardPointLedger
			db.Where("user_id = ? AND type = ?", user.ID, models.LedgerTypeAdminAdjustment).Find(&ledgers)
			if len(ledgers) != 1 {
				t.Errorf("Expected 1 admin adjustment ledger, got %d", len(ledgers))
			}
		})
	}
}

// Helper functions for tests

func setupTestDB(t *testing.T) *gorm.DB {
	// This would connect to a test database
	// For now, we'll use the main DB connection if available
	// In real implementation, this should use a separate test database
	if database.DB == nil {
		t.Skip("Database not initialized, skipping integration tests")
	}
	return database.DB
}

func teardownTestDB(db *gorm.DB) {
	// Cleanup if needed
}

func getEnv(key string) string {
	return os.Getenv(key)
}

func setEnv(key, value string) {
	_ = os.Setenv(key, value)
}

// redeemRewardTx is a testable version of the redemption logic
func redeemRewardTx(tx *gorm.DB, userID, itemID uint, idempotencyKey string) error {
	var existingRedemption models.RewardRedemption
	err := tx.Where("idempotency_key = ?", idempotencyKey).First(&existingRedemption).Error
	if err == nil {
		return nil // already processed
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	var item models.RewardItem
	if err := tx.Set("gorm:query_option", "FOR UPDATE").
		Where("id = ? AND is_active = ?", itemID, true).
		First(&item).Error; err != nil {
		return err
	}

	if item.Stock > 0 {
		var redeemedCount int64
		tx.Model(&models.RewardRedemption{}).
			Where("reward_item_id = ? AND status = ?", item.ID, "completed").
			Count(&redeemedCount)
		if int(redeemedCount) >= item.Stock {
			return errors.New("stock exhausted")
		}
	}

	account, err := getOrCreatePointAccount(tx, userID)
	if err != nil {
		return err
	}

	if account.Balance < item.PointsCost {
		return errors.New("insufficient points")
	}

	newBalance := account.Balance - item.PointsCost
	account.Balance = newBalance
	account.LifetimeRedeemed += item.PointsCost
	if err := tx.Save(account).Error; err != nil {
		return err
	}

	if err := addLedgerEntry(tx, userID, -int64(item.PointsCost), models.LedgerTypeRedeemDebit,
		"reward_item", item.ID, "Penukaran reward: "+item.Name, newBalance); err != nil {
		return err
	}

	redemption := models.RewardRedemption{
		UserID:         userID,
		RewardItemID:   item.ID,
		PointsSpent:    item.PointsCost,
		Status:         "completed",
		IdempotencyKey: idempotencyKey,
	}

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

		code := "REWARD-TEST-" + idempotencyKey
		if len(code) > 50 {
			code = code[:50]
		}

		startsAt := time.Now()
		endsAt := startsAt.AddDate(0, 0, voucherConfig.ValidityDays)
		if voucherConfig.ValidityDays <= 0 {
			endsAt = startsAt.AddDate(0, 3, 0)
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
			voucher.DiscountValue = 10000
		}

		if err := tx.Create(&voucher).Error; err != nil {
			return err
		}
		redemption.IssuedVoucherID = &voucher.ID
	}

	if err := tx.Create(&redemption).Error; err != nil {
		return err
	}

	if item.RewardType == models.RewardTypeBadge {
		ownership := models.BadgeOwnership{
			UserID:       userID,
			RewardItemID: item.ID,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&ownership).Error; err != nil {
			return err
		}
	}

	return nil
}

func adminAdjustPointsTx(tx *gorm.DB, adminID, userID uint, amount int64, reason, refType string, refID uint) error {
	account, err := getOrCreatePointAccount(tx, userID)
	if err != nil {
		return err
	}

	newBalance := int64(account.Balance) + amount
	if newBalance < 0 {
		return errors.New("adjustment would make balance negative")
	}

	account.Balance = uint64(newBalance)
	if amount > 0 {
		account.LifetimeEarned += uint64(amount)
	} else {
		account.LifetimeRedeemed += uint64(-amount)
	}
	if err := tx.Save(account).Error; err != nil {
		return err
	}

	desc := "Penyesuaian admin: " + reason + " (oleh admin #" + strconv.FormatUint(uint64(adminID), 10) + ")"
	if refType != "" && refID > 0 {
		desc += " [" + refType + " #" + strconv.FormatUint(uint64(refID), 10) + "]"
	}

	return addLedgerEntry(tx, userID, amount, models.LedgerTypeAdminAdjustment,
		refType, refID, desc, uint64(newBalance))
}
