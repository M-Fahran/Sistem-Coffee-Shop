package internal

import (
	"github.com/gin-gonic/gin"

	"coffeeshop/internal/support/exception"
	"coffeeshop/internal/support/httpx"
)

// Context keys. `user_id` and `role` keep the same strings the rate limiter
// and handlers already read.
const (
	CtxUserID = "user_id"
	CtxRole   = "role"
	CtxRoles  = "roles"
	CtxSub    = "keycloak_sub"
)

// RequireStaff validates a Keycloak access token and resolves the local
// employee profile. Verification failure is 401; a valid token for an
// unprovisioned/disabled employee is 403.
func (s *Service) RequireStaff() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := httpx.BearerToken(c)
		if !ok {
			httpx.Abort(c, exception.Unauthorized("AUTH_401", "authentication required"))
			return
		}

		p, err := s.Authenticate(c.Request.Context(), raw)
		if err != nil {
			httpx.Abort(c, err)
			return
		}

		c.Set(CtxUserID, p.UserID)
		c.Set(CtxRole, p.Primary)
		c.Set(CtxRoles, p.Roles)
		c.Set(CtxSub, p.Subject)
		c.Next()
	}
}

// RequireRole limits access to any of the given roles. Must run after
// RequireStaff. A user with multiple roles passes if any matches.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		userRoles, ok := Roles(c)
		if !ok {
			httpx.Abort(c, exception.Unauthorized("AUTH_401", "authentication required"))
			return
		}
		for _, r := range userRoles {
			if _, permitted := allowed[r]; permitted {
				c.Next()
				return
			}
		}
		httpx.Abort(c, exception.Forbidden("AUTH_403", "insufficient permission"))
	}
}

// ============================================================================
// Accessors
// ============================================================================

func UserID(c *gin.Context) (int64, bool) { return httpx.Get[int64](c, CtxUserID) }

func RoleName(c *gin.Context) (string, bool) { return httpx.Get[string](c, CtxRole) }

func Roles(c *gin.Context) ([]string, bool) { return httpx.Get[[]string](c, CtxRoles) }

func KeycloakSubject(c *gin.Context) (string, bool) { return httpx.Get[string](c, CtxSub) }
