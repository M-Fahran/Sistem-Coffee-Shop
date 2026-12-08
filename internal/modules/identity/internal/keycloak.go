package internal

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"coffeeshop/internal/config"
)

// ErrInvalidCredentials is returned by Login when Keycloak rejects the password.
var ErrInvalidCredentials = errors.New("invalid credentials")

const (
	jwksCacheTTL = 5 * time.Minute
	httpTimeout  = 5 * time.Second
	clockSkew    = 30 * time.Second
)

// Claims is the subset of a Keycloak access token the API relies on.
type Claims struct {
	Subject     string `json:"sub"`
	Email       string `json:"email"`
	Username    string `json:"preferred_username"`
	AZP         string `json:"azp"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	jwt.RegisteredClaims
}

// Keycloak verifies staff access tokens and performs the password grant used
// by the compatibility /auth/login endpoint. It caches JWKS keys.
type Keycloak struct {
	issuer       string
	jwksURL      string
	tokenURL     string
	clientID     string
	clientSecret string
	http         *http.Client

	mu        sync.Mutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
}

func NewKeycloak(cfg config.KeycloakConfig) *Keycloak {
	return &Keycloak{
		issuer:       strings.TrimRight(cfg.Issuer, "/"),
		jwksURL:      cfg.JWKSURL,
		tokenURL:     cfg.TokenURL,
		clientID:     cfg.ClientID,
		clientSecret: cfg.ClientSecret,
		http:         &http.Client{Timeout: httpTimeout},
		keys:         map[string]*rsa.PublicKey{},
	}
}

// Verify validates signature (RS256, via JWKS), issuer, expiry, and the
// authorized party (azp) claim.
func (k *Keycloak) Verify(ctx context.Context, raw string) (*Claims, error) {
	claims := &Claims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(k.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(clockSkew),
	)

	tok, err := parser.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return k.key(ctx, kid)
	})
	if err != nil || !tok.Valid {
		return nil, fmt.Errorf("verify token: %w", err)
	}
	if claims.AZP != k.clientID {
		return nil, fmt.Errorf("unexpected azp %q", claims.AZP)
	}
	return claims, nil
}

// Login performs the OIDC password grant. Returns the access token and its
// expiry. 400/401 from Keycloak is a credential rejection.
func (k *Keycloak) Login(ctx context.Context, username, password string) (string, time.Time, error) {
	form := url.Values{}
	form.Set("grant_type", "password")
	form.Set("client_id", k.clientID)
	form.Set("client_secret", k.clientSecret)
	form.Set("username", username)
	form.Set("password", password)
	form.Set("scope", "openid email")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, k.tokenURL,
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.http.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("keycloak token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, resp.Body)
		return "", time.Time{}, ErrInvalidCredentials
	}
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return "", time.Time{}, fmt.Errorf("keycloak token status %d", resp.StatusCode)
	}

	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", time.Time{}, fmt.Errorf("decode token response: %w", err)
	}
	if out.AccessToken == "" {
		return "", time.Time{}, errors.New("empty access token")
	}
	if out.ExpiresIn <= 0 {
		out.ExpiresIn = 300
	}
	return out.AccessToken, time.Now().Add(time.Duration(out.ExpiresIn) * time.Second), nil
}

func (k *Keycloak) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()

	if time.Since(k.fetchedAt) < jwksCacheTTL {
		if key, ok := k.keys[kid]; ok {
			return key, nil
		}
	}

	if err := k.refreshLocked(ctx); err != nil {
		return nil, err
	}
	if key, ok := k.keys[kid]; ok {
		return key, nil
	}
	return nil, fmt.Errorf("unknown jwks kid %q", kid)
}

func (k *Keycloak) refreshLocked(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, k.jwksURL, nil)
	if err != nil {
		return err
	}
	resp, err := k.http.Do(req)
	if err != nil {
		return fmt.Errorf("fetch jwks: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks status %d", resp.StatusCode)
	}

	var jwks struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return fmt.Errorf("decode jwks: %w", err)
	}

	keys := make(map[string]*rsa.PublicKey, len(jwks.Keys))
	for _, jwk := range jwks.Keys {
		if jwk.Kty != "RSA" || jwk.N == "" || jwk.E == "" {
			continue
		}
		nb, err := base64.RawURLEncoding.DecodeString(jwk.N)
		if err != nil {
			continue
		}
		eb, err := base64.RawURLEncoding.DecodeString(jwk.E)
		if err != nil {
			continue
		}
		e := 0
		for _, b := range eb {
			e = e<<8 + int(b)
		}
		if e == 0 {
			continue
		}
		keys[jwk.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}
	}
	if len(keys) == 0 {
		return errors.New("jwks contains no RSA keys")
	}

	k.keys = keys
	k.fetchedAt = time.Now()
	return nil
}
