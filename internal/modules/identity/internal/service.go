package internal

import (
	"context"
	"errors"
	"time"

	"coffeeshop/internal/config"
	"coffeeshop/internal/support/exception"
)

// Service authenticates staff through Keycloak and maps a verified token to a
// provisioned local user (the profile rows orders/payments reference).
type Service struct {
	repo *Repository
	kc   *Keycloak
}

func NewService(repo *Repository, kc *Keycloak) *Service {
	return &Service{repo: repo, kc: kc}
}

// AuthResult is the result of a login, ready for the handler.
type AuthResult struct {
	Token     string
	ExpiresAt time.Time
	User      *User
	Roles     []string
	Primary   string
}

// Principal is an authenticated staff request.
type Principal struct {
	UserID  int64
	Email   string
	Subject string
	Roles   []string
	Primary string
}

// Login performs the Keycloak password grant and resolves the local profile.
func (s *Service) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	token, expiresAt, err := s.kc.Login(ctx, email, password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return nil, exception.Unauthorized("AUTH_401", "invalid credentials")
		}
		return nil, exception.Internal(err)
	}

	claims, err := s.kc.Verify(ctx, token)
	if err != nil {
		return nil, exception.Internal(err)
	}

	user, roles, err := s.resolve(ctx, claims)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
		Roles:     roles,
		Primary:   primaryRole(roles),
	}, nil
}

// Authenticate verifies a bearer token on every staff request.
func (s *Service) Authenticate(ctx context.Context, raw string) (*Principal, error) {
	claims, err := s.kc.Verify(ctx, raw)
	if err != nil {
		return nil, exception.Unauthorized("AUTH_401", "invalid or expired token")
	}

	user, roles, err := s.resolve(ctx, claims)
	if err != nil {
		return nil, err
	}

	return &Principal{
		UserID:  user.ID,
		Email:   user.Email,
		Subject: claims.Subject,
		Roles:   roles,
		Primary: primaryRole(roles),
	}, nil
}

// resolve links the Keycloak identity to a provisioned employee. A valid token
// for an unknown email is 403 — Keycloak authenticates, the local directory
// authorizes employment.
func (s *Service) resolve(ctx context.Context, c *Claims) (*User, []string, error) {
	if c.Subject == "" {
		return nil, nil, exception.Unauthorized("AUTH_401", "invalid token subject")
	}

	email := c.Email
	if email == "" {
		email = c.Username
	}

	user, err := s.repo.GetByKeycloakSub(ctx, c.Subject)
	if err != nil && !errors.Is(err, config.ErrNoRows) {
		return nil, nil, exception.Internal(err)
	}

	if user == nil {
		user, err = s.repo.GetByEmail(ctx, email)
		if errors.Is(err, config.ErrNoRows) {
			return nil, nil, exception.Forbidden("AUTH_403", "staff account not provisioned")
		}
		if err != nil {
			return nil, nil, exception.Internal(err)
		}
		// Best effort: a failed link is retried on the next request.
		_ = s.repo.LinkKeycloakSub(ctx, user.ID, c.Subject)
	}

	if !user.IsActive {
		return nil, nil, exception.Forbidden("AUTH_403", "staff account is disabled")
	}

	roles := recognizedRoles(c.RealmAccess.Roles)
	if len(roles) == 0 {
		return nil, nil, exception.Forbidden("AUTH_403", "no recognized role")
	}
	return user, roles, nil
}

// recognizedRoles keeps only roles this API understands.
func recognizedRoles(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, 2)
	for _, r := range raw {
		if r != "admin" && r != "cashier" {
			continue
		}
		if _, dup := seen[r]; dup {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	return out
}

func primaryRole(roles []string) string {
	for _, r := range roles {
		if r == "admin" {
			return "admin"
		}
	}
	for _, r := range roles {
		if r == "cashier" {
			return "cashier"
		}
	}
	if len(roles) > 0 {
		return roles[0]
	}
	return ""
}
