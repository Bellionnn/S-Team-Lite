package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders menambahkan header keamanan pada setiap respons.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Next()
	}
}

// RateLimiter adalah rate limiter sederhana berbasis in-memory per IP.
type RateLimiter struct {
	mu      sync.Mutex
	clients map[string][]time.Time
	limit   int
	window  time.Duration
}

// NewRateLimiter membuat rate limiter baru.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		clients: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
	}
}

// Allow memeriksa apakah request dari key diperbolehkan.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	timestamps, ok := rl.clients[key]
	if !ok {
		timestamps = []time.Time{}
	}

	valid := make([]time.Time, 0, len(timestamps))
	for _, t := range timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= rl.limit {
		rl.clients[key] = valid
		return false
	}

	valid = append(valid, now)
	rl.clients[key] = valid
	return true
}

// RateLimitMiddleware menghasilkan middleware rate limit berdasarkan IP.
func RateLimitMiddleware(rl *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !rl.Allow(ip) {
			c.Header("Retry-After", "60")
			c.Header("Cache-Control", "no-store")
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Terlalu banyak permintaan, silakan coba lagi nanti"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// CSRFMiddleware melakukan perlindungan double-submit cookie untuk
// metode yang mengubah state (POST, PUT, PATCH, DELETE).
// Token CSRF dibaca dari cookie XSRF-TOKEN dan harus cocok dengan
// header X-CSRF-Token.
func CSRFMiddleware(exemptPaths ...string) gin.HandlerFunc {
	exempt := make(map[string]bool, len(exemptPaths))
	for _, p := range exemptPaths {
		exempt[p] = true
	}

	stateChanging := map[string]bool{
		"POST":   true,
		"PUT":    true,
		"PATCH":  true,
		"DELETE": true,
	}

	return func(c *gin.Context) {
		if !stateChanging[c.Request.Method] {
			c.Next()
			return
		}

		if exempt[c.Request.URL.Path] {
			c.Next()
			return
		}

		cookieToken, err := c.Cookie("XSRF-TOKEN")
		if err != nil || cookieToken == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "CSRF token tidak ditemukan"})
			c.Abort()
			return
		}

		headerToken := c.GetHeader("X-CSRF-Token")
		if headerToken == "" || len(headerToken) != len(cookieToken) || subtle.ConstantTimeCompare([]byte(headerToken), []byte(cookieToken)) != 1 {
			c.JSON(http.StatusForbidden, gin.H{"error": "CSRF token tidak valid"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GenerateCSRFToken menghasilkan token CSRF acak.
func GenerateCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(b)), nil
}
