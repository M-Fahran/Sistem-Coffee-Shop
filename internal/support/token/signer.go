// Package token menyediakan mekanisme penerbitan dan verifikasi JWT.
//
// Package ini TIDAK tahu jenis token apa pun. Setiap modul mendefinisikan
// claims dan masa berlakunya sendiri (identity untuk staff, table untuk
// session pelanggan), lalu memakai Signer dengan `purpose` yang berbeda.
//
// Setiap purpose menurunkan kunci tanda tangan sendiri dari satu JWT_SECRET,
// jadi token milik satu modul secara kriptografis tidak mungkin diterima
// modul lain, bahkan kalau isi claim-nya dipalsukan.
//
// Package ini sengaja tidak menyentuh Redis maupun database, supaya bisa
// diuji tanpa infrastruktur. Pengecekan pencabutan dilakukan di middleware.
package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const clockSkew = 30 * time.Second

// signingMethod dikunci ke HS256 — menutup algorithm confusion.
var signingMethod = jwt.SigningMethodHS256

var (
	ErrInvalidToken = errors.New("token tidak valid")
	ErrWrongType    = errors.New("jenis token tidak sesuai")
)

// Signer menerbitkan dan memverifikasi token untuk satu purpose.
type Signer struct {
	key      []byte
	issuer   string
	audience string
}

// NewSigner membuat Signer dengan kunci turunan khusus purpose.
//
// purpose WAJIB tetap "staff_access" dan "table_session": nilai ini ikut
// membentuk kunci, jadi mengubahnya membuat semua token yang sudah terbit
// langsung tidak valid.
func NewSigner(secret, purpose, issuer, audience string) *Signer {
	return &Signer{
		key:      deriveKey(secret, purpose),
		issuer:   issuer,
		audience: audience,
	}
}

// deriveKey membuat kunci terpisah per jenis token dari satu JWT_SECRET,
// supaya pemisahan tidak cuma bergantung pada claim "typ".
func deriveKey(secret, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("coffeeshop/v1/" + purpose))
	return mac.Sum(nil)
}

// Registered mengisi claim standar (iss, aud, iat, nbf, exp, jti, sub).
func (s *Signer) Registered(subject string, now, expiresAt time.Time) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   subject,
		Issuer:    s.issuer,
		Audience:  jwt.ClaimStrings{s.audience},
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
		ID:        newJTI(),
	}
}

// Sign menandatangani claims dengan kunci purpose ini.
func (s *Signer) Sign(claims jwt.Claims) (string, error) {
	signed, err := jwt.NewWithClaims(signingMethod, claims).SignedString(s.key)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// Parse memverifikasi tanda tangan, algoritma, issuer, audience, dan masa
// berlaku, lalu mengisi claims. Semua kegagalan dilaporkan sebagai
// ErrInvalidToken — penyebab sebenarnya sengaja tidak dibocorkan.
func (s *Signer) Parse(raw string, claims jwt.Claims) error {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{signingMethod.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithAudience(s.audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(clockSkew),
	)

	tok, err := parser.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
		return s.key, nil
	})
	if err != nil || !tok.Valid {
		return ErrInvalidToken
	}
	return nil
}

func newJTI() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}
