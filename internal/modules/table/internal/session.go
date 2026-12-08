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

// Session pelanggan = token berumur pendek hasil menukar QR token meja.
// Token ini dimiliki modul table, bukan identity: staff dan pelanggan
// memakai kunci tanda tangan berbeda dan tidak bisa saling menggantikan.

const (
	// tokenPurpose membentuk kunci tanda tangan dan nilai claim "typ".
	// Jangan diubah: semua session yang sedang berjalan langsung tidak valid.
	tokenPurpose = "table_session"

	// SessionTTL adalah umur session pelanggan setelah scan QR.
	SessionTTL = 2 * time.Hour
)

// Kunci context. Nilainya sama dengan sebelum refactor, karena rate limiter
// dan handler lain membaca string yang sama.
const (
	CtxTableID     = "table_id"
	CtxTableNumber = "table_number"
	ctxTokenID     = "token_id"
	ctxExpiresAt   = "token_expires_at"
)

// tableScope membentuk kunci scope epoch pencabutan satu meja.
func tableScope(tableID int64) string { return fmt.Sprintf("table:%d", tableID) }

type tableClaims struct {
	TableID     int64  `json:"tid"`
	TableNumber string `json:"tnum"`
	Type        string `json:"typ"`
	Epoch       int64  `json:"epc"`
	jwt.RegisteredClaims
}

func (c *tableClaims) TokenID() string { return c.ID }
func (c *tableClaims) Scope() string   { return tableScope(c.TableID) }
func (c *tableClaims) EpochAt() int64  { return c.Epoch }

// SessionManager menerbitkan dan memverifikasi session pelanggan.
type SessionManager struct {
	signer *token.Signer
}

func NewSessionManager(cfg *config.Config) *SessionManager {
	return &SessionManager{
		signer: token.NewSigner(cfg.JWT.Secret, tokenPurpose, cfg.JWT.Issuer, cfg.JWT.Audience),
	}
}

// Issue menerbitkan session untuk satu meja.
// epoch diambil pemanggil dari RevocationStore.CurrentEpoch(tableScope(id)).
func (m *SessionManager) Issue(tableID int64, tableNumber string, epoch int64) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(SessionTTL)

	claims := tableClaims{
		TableID:          tableID,
		TableNumber:      tableNumber,
		Type:             tokenPurpose,
		Epoch:            epoch,
		RegisteredClaims: m.signer.Registered(tableScope(tableID), now, expiresAt),
	}
	signed, err := m.signer.Sign(claims)
	return signed, expiresAt, err
}

func (m *SessionManager) parse(raw string) (*tableClaims, error) {
	claims := &tableClaims{}
	if err := m.signer.Parse(raw, claims); err != nil {
		return nil, err
	}
	if claims.Type != tokenPurpose {
		return nil, token.ErrWrongType
	}
	if claims.TableID <= 0 {
		return nil, token.ErrInvalidToken
	}
	return claims, nil
}

// RequireSession memvalidasi session pelanggan hasil scan QR.
//
// Handler di belakangnya mengambil meja lewat CurrentTable(c) — tidak boleh
// dari body request, karena itu artinya pelanggan bisa memesan atas nama
// meja lain.
func (m *SessionManager) RequireSession(rev httpx.Revoker) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := httpx.BearerToken(c)
		if !ok {
			httpx.Abort(c, exception.Unauthorized("SESSION_401", "table session required"))
			return
		}

		claims, err := m.parse(raw)
		if err != nil {
			httpx.Abort(c, exception.Unauthorized("SESSION_401", "session expired, please rescan the QR code"))
			return
		}

		if httpx.IsRevoked(c, rev, claims) {
			httpx.Abort(c, exception.Unauthorized("SESSION_401", "session ended, please rescan the QR code"))
			return
		}

		c.Set(CtxTableID, claims.TableID)
		c.Set(CtxTableNumber, claims.TableNumber)
		c.Set(ctxTokenID, claims.TokenID())
		if claims.ExpiresAt != nil {
			c.Set(ctxExpiresAt, claims.ExpiresAt.Time)
		}
		c.Next()
	}
}

// TableRef adalah meja yang sedang dipakai session ini.
type TableRef struct {
	ID     int64
	Number string
}

// CurrentTable membaca meja dari context yang diisi RequireSession.
func CurrentTable(c *gin.Context) (TableRef, bool) {
	id, ok := httpx.Get[int64](c, CtxTableID)
	if !ok {
		return TableRef{}, false
	}
	number, _ := httpx.Get[string](c, CtxTableNumber)
	return TableRef{ID: id, Number: number}, true
}
