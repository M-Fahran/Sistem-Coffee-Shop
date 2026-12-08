package internal

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"coffeeshop/internal/config"
	"coffeeshop/internal/support/exception"
	"coffeeshop/internal/support/httpx"
	"coffeeshop/internal/support/token"
)

// Token staff = access token hasil login username/password. Dimiliki modul
// identity; session pelanggan milik modul table dan memakai kunci berbeda.

// tokenPurpose membentuk kunci tanda tangan dan nilai claim "typ".
// Jangan diubah: semua token staff yang sedang berjalan langsung tidak valid.
const tokenPurpose = "staff_access"

// Kunci context. Nilainya sama dengan sebelum refactor, karena rate limiter
// dan handler lain membaca string yang sama (mis. "user_id", "role").
const (
	CtxUserID    = "user_id"
	CtxRole      = "role"
	CtxTokenID   = "token_id"
	CtxExpiresAt = "token_expires_at"
)

// userScope membentuk kunci scope epoch pencabutan satu user.
func userScope(userID int64) string { return fmt.Sprintf("user:%d", userID) }

type staffClaims struct {
	UserID int64  `json:"uid"`
	Role   string `json:"role"`
	Type   string `json:"typ"`
	Epoch  int64  `json:"epc"`
	jwt.RegisteredClaims
}

func (c *staffClaims) TokenID() string { return c.ID }
func (c *staffClaims) Scope() string   { return userScope(c.UserID) }
func (c *staffClaims) EpochAt() int64  { return c.Epoch }

// TokenManager menerbitkan dan memverifikasi access token staff.
type TokenManager struct {
	signer    *token.Signer
	accessTTL time.Duration
}

func NewTokenManager(cfg *config.Config) *TokenManager {
	return &TokenManager{
		signer:    token.NewSigner(cfg.JWT.Secret, tokenPurpose, cfg.JWT.Issuer, cfg.JWT.Audience),
		accessTTL: cfg.JWT.AccessExpireDuration(),
	}
}

// Issue menerbitkan access token untuk admin/kasir.
// epoch diambil pemanggil dari RevocationStore.CurrentEpoch(userScope(id)).
func (m *TokenManager) Issue(userID int64, role string, epoch int64) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(m.accessTTL)

	claims := staffClaims{
		UserID:           userID,
		Role:             role,
		Type:             tokenPurpose,
		Epoch:            epoch,
		RegisteredClaims: m.signer.Registered(userScope(userID), now, expiresAt),
	}
	signed, err := m.signer.Sign(claims)
	return signed, expiresAt, err
}

func (m *TokenManager) parse(raw string) (*staffClaims, error) {
	claims := &staffClaims{}
	if err := m.signer.Parse(raw, claims); err != nil {
		return nil, err
	}
	if claims.Type != tokenPurpose {
		return nil, token.ErrWrongType
	}
	if claims.UserID <= 0 || claims.Role == "" {
		return nil, token.ErrInvalidToken
	}
	return claims, nil
}

// ============================================================================
// Middleware
// ============================================================================

// RequireStaff memvalidasi access token admin/kasir.
func (m *TokenManager) RequireStaff(rev httpx.Revoker) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := httpx.BearerToken(c)
		if !ok {
			httpx.Abort(c, exception.Unauthorized("AUTH_401", "authentication required"))
			return
		}

		claims, err := m.parse(raw)
		if err != nil {
			httpx.Abort(c, exception.Unauthorized("AUTH_401", "invalid or expired token"))
			return
		}

		if httpx.IsRevoked(c, rev, claims) {
			httpx.Abort(c, exception.Unauthorized("AUTH_401", "session has been revoked, please log in again"))
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxRole, claims.Role)
		c.Set(CtxTokenID, claims.TokenID())
		if claims.ExpiresAt != nil {
			c.Set(CtxExpiresAt, claims.ExpiresAt.Time)
		}
		c.Next()
	}
}

// RequireRole membatasi akses ke role tertentu. Harus dipasang setelah
// RequireStaff.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		role, ok := RoleName(c)
		if !ok {
			httpx.Abort(c, exception.Unauthorized("AUTH_401", "authentication required"))
			return
		}
		if _, permitted := allowed[role]; !permitted {
			httpx.Abort(c, exception.Forbidden("AUTH_403", "insufficient permission"))
			return
		}
		c.Next()
	}
}

// ============================================================================
// Accessor
// ============================================================================

func UserID(c *gin.Context) (int64, bool) { return httpx.Get[int64](c, CtxUserID) }

func RoleName(c *gin.Context) (string, bool) { return httpx.Get[string](c, CtxRole) }

func TokenID(c *gin.Context) (string, bool) { return httpx.Get[string](c, CtxTokenID) }

// ExpiresAt mengembalikan waktu kedaluwarsa token yang sedang dipakai.
func ExpiresAt(c *gin.Context) (time.Time, bool) { return httpx.Get[time.Time](c, CtxExpiresAt) }
