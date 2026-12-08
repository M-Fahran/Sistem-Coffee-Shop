// Package httpx berisi helper HTTP yang dipakai lintas modul.
//
// Isinya hanya mekanisme (baca header Bearer, cek pencabutan, kunci group
// rute) dan tidak tahu apa itu meja, user, atau pesanan. Jenis token dan
// aturan aksesnya tetap milik modul masing-masing.
//
// Package ini kandidat pindah ke internal/platform/httpx pada Phase 1.
package httpx

import (
	"context"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"
)

const bearerPrefix = "Bearer "

// RouteGroups adalah group rute yang dibuat composition root dan diberikan
// ke setiap modul. Modul mendaftarkan rutenya sendiri di group yang sesuai,
// jadi pemasangan auth tetap terpusat di satu tempat.
type RouteGroups struct {
	Public   *gin.RouterGroup // tanpa auth
	Customer *gin.RouterGroup // butuh session meja (scan QR)
	Staff    *gin.RouterGroup // butuh token staff (admin + kasir)
	Admin    *gin.RouterGroup // staff + role admin
}

// Claims adalah yang dibutuhkan pengecekan pencabutan, apa pun jenis tokennya.
type Claims interface {
	TokenID() string
	Scope() string
	EpochAt() int64
}

// Revoker adalah kontrak minimal untuk mengecek pencabutan. Berupa interface
// supaya middleware bisa diuji tanpa Redis.
type Revoker interface {
	IsRevoked(ctx context.Context, jti, scope string, tokenEpoch int64) (bool, error)
}

// BearerToken membaca header Authorization dengan pengecekan skema yang ketat.
// "Bearer<token>" tanpa spasi ditolak, skema selain Bearer ditolak.
func BearerToken(c *gin.Context) (string, bool) {
	header := c.GetHeader("Authorization")
	if len(header) <= len(bearerPrefix) {
		return "", false
	}
	if !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
		return "", false
	}

	raw := strings.TrimSpace(header[len(bearerPrefix):])
	if raw == "" {
		return "", false
	}
	return raw, true
}

// Abort mencatat error ke pipeline error handler lalu menghentikan request.
func Abort(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

// IsRevoked mengecek denylist dan epoch dalam satu round trip Redis.
//
// Kalau Redis tidak bisa dihubungi, request DILANJUTKAN (fail-open) dan
// dicatat sebagai warning. Alasannya: Redis mati sebaiknya tidak mematikan
// seluruh kedai. Konsekuensinya, selama Redis down, session yang sudah dicabut
// masih bisa dipakai sampai token kedaluwarsa sendiri.
//
// Kalau kamu lebih memilih fail-closed, ganti `return false` di cabang error
// menjadi `return true`.
func IsRevoked(c *gin.Context, rev Revoker, claims Claims) bool {
	if rev == nil {
		return false
	}

	revoked, err := rev.IsRevoked(
		c.Request.Context(),
		claims.TokenID(),
		claims.Scope(),
		claims.EpochAt(),
	)
	if err != nil {
		slog.Warn("revocation check failed, allowing request",
			"scope", claims.Scope(),
			"path", c.Request.URL.Path,
			"err", err,
		)
		return false
	}
	return revoked
}

// Get membaca nilai bertipe dari context. Tipe yang tidak cocok dianggap
// tidak ada, bukan panic.
func Get[T any](c *gin.Context, key string) (T, bool) {
	var zero T
	v, ok := c.Get(key)
	if !ok {
		return zero, false
	}
	typed, ok := v.(T)
	if !ok {
		return zero, false
	}
	return typed, true
}
