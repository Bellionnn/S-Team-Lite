package middleware

import (
	"sync"
	"time"
)

// revokedToken secara in-memory mencatat JTI token yang telah dicabut
// (logout). Hilang saat server restart; persisted revocation memerlukan
// perubahan database dan masuk paket persetujuan DB.
var (
	revokedTokens     = make(map[string]time.Time)
	userRevokedBefore = make(map[uint]time.Time)
	revokedTokensMu   sync.RWMutex
)

// RevokeToken menandai JTI token sebagai dicabut.
func RevokeToken(jti string, expiresAt time.Time) {
	if jti == "" {
		return
	}
	revokedTokensMu.Lock()
	defer revokedTokensMu.Unlock()
	revokedTokens[jti] = expiresAt
}

// RevokeUserTokens mencabut seluruh token pengguna yang diterbitkan sebelum
// atau pada saat `at` (misalnya setelah perubahan password).
func RevokeUserTokens(userID uint, at time.Time) {
	if userID == 0 {
		return
	}
	revokedTokensMu.Lock()
	defer revokedTokensMu.Unlock()
	if current, ok := userRevokedBefore[userID]; !ok || at.After(current) {
		userRevokedBefore[userID] = at
	}
}

// IsRevoked memeriksa apakah JTI token telah dicabut.
func IsRevoked(jti string) bool {
	if jti == "" {
		return false
	}
	revokedTokensMu.RLock()
	defer revokedTokensMu.RUnlock()
	_, ok := revokedTokens[jti]
	return ok
}

// IsUserTokenRevoked memeriksa apakah token yang diterbitkan pada issuedAt
// sudah dicabut melalui pencabutan tingkat pengguna.
func IsUserTokenRevoked(userID uint, issuedAt time.Time) bool {
	revokedTokensMu.RLock()
	defer revokedTokensMu.RUnlock()
	cutoff, ok := userRevokedBefore[userID]
	if !ok {
		return false
	}
	// Token dengan iat setelah cutoff tetap berlaku.
	return !issuedAt.After(cutoff)
}

// PurgeExpiredMembers menghapus entri revoked yang sudah lewat masa berlaku
// agar map tidak tumbuh tanpa batas. Dipanggil secara periodik.
func PurgeExpiredMembers(now time.Time) {
	revokedTokensMu.Lock()
	defer revokedTokensMu.Unlock()
	for jti, expiresAt := range revokedTokens {
		if now.After(expiresAt) {
			delete(revokedTokens, jti)
		}
	}
	// Token berlaku maksimal 7 hari; cutoff yang lebih lama dari itu tidak
	// lagi relevan untuk token mana pun yang valid.
	for userID, cutoff := range userRevokedBefore {
		if now.After(cutoff.Add(7 * 24 * time.Hour)) {
			delete(userRevokedBefore, userID)
		}
	}
}
