package identity

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/identity/internal"
	"coffeeshop/internal/support/httpx"
)

// Deps are the module's dependencies. Redis is used only by route rate limiters.
type Deps struct {
	Config *config.Config
	Pool   *pgxpool.Pool
	Redis  *config.RedisClient
}

// Module wires the identity repository, Keycloak client, and handlers.
type Module struct {
	handler *internal.Handler
	svc     *internal.Service
	rdb     *config.RedisClient
}

var _ API = (*Module)(nil)

func New(d Deps) (*Module, error) {
	switch {
	case d.Config == nil:
		return nil, errors.New("identity: Config is required")
	case d.Pool == nil:
		return nil, errors.New("identity: Pool is required")
	case d.Redis == nil:
		return nil, errors.New("identity: Redis is required")
	}

	kc := internal.NewKeycloak(d.Config.Keycloak)
	svc := internal.NewService(internal.NewRepository(d.Pool), kc)

	return &Module{
		handler: internal.NewHandler(svc),
		svc:     svc,
		rdb:     d.Redis,
	}, nil
}

// RequireStaff memenuhi API.
func (m *Module) RequireStaff() gin.HandlerFunc { return m.svc.RequireStaff() }

// RequireRole memenuhi API.
func (m *Module) RequireRole(roles ...Role) gin.HandlerFunc {
	names := make([]string, 0, len(roles))
	for _, r := range roles {
		names = append(names, r.String())
	}
	return internal.RequireRole(names...)
}

// RegisterRoutes memasang rute auth di group milik composition root.
func (m *Module) RegisterRoutes(g httpx.RouteGroups) {
	internal.RegisterRoutes(g, m.handler, m.rdb)
}
