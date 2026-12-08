package identity

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/identity/internal"
	"coffeeshop/internal/support/cache"
	"coffeeshop/internal/support/httpx"
)

// Deps adalah semua yang dibutuhkan modul identity. Semuanya wajib terisi.
type Deps struct {
	Config     *config.Config
	Pool       *pgxpool.Pool
	Redis      *config.RedisClient
	Revocation *cache.RevocationStore
}

// Module merangkai repository, service, dan handler milik identity.
type Module struct {
	handler    *internal.Handler
	tokens     *internal.TokenManager
	revocation httpx.Revoker
	rdb        *config.RedisClient
}

var _ API = (*Module)(nil)

// New membuat modul identity. Dependensi yang kosong ditolak di sini, bukan
// meledak sebagai nil pointer saat request pertama — khusus Revocation,
// nil berarti logout dan pencabutan session diam-diam mati.
func New(d Deps) (*Module, error) {
	switch {
	case d.Config == nil:
		return nil, errors.New("identity: Config is required")
	case d.Pool == nil:
		return nil, errors.New("identity: Pool is required")
	case d.Redis == nil:
		return nil, errors.New("identity: Redis is required")
	case d.Revocation == nil:
		return nil, errors.New("identity: Revocation is required")
	}

	tokens := internal.NewTokenManager(d.Config)
	svc := internal.NewService(internal.NewRepository(d.Pool), tokens, d.Revocation)

	return &Module{
		handler:    internal.NewHandler(svc),
		tokens:     tokens,
		revocation: d.Revocation,
		rdb:        d.Redis,
	}, nil
}

// RequireStaff memenuhi API.
func (m *Module) RequireStaff() gin.HandlerFunc {
	return m.tokens.RequireStaff(m.revocation)
}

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
