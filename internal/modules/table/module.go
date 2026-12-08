// Package table memiliki tabel `tables`, QR token meja, dan session pelanggan.
//
// Modul lain hanya boleh memakai permukaan publik di api.go, types.go, dan file
// ini. Isi internal/ tidak bisa diimpor dari luar modul.
package table

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/table/internal"
	"coffeeshop/internal/support/cache"
	"coffeeshop/internal/support/httpx"
)

// Module merangkai repository, service, dan handler milik table.
type Module struct {
	handler  *internal.Handler
	sessions *internal.SessionManager
	rev      httpx.Revoker
	rdb      *config.RedisClient
	log      *slog.Logger
}

var _ API = (*Module)(nil)

// NewModule merakit modul table.
//
// rev dipakai untuk dua hal: menanam epoch pencabutan ke session yang terbit,
// dan memeriksa pencabutan di RequireSession.
func NewModule(
	pool *config.Pool,
	rdb *config.RedisClient,
	cfg *config.Config,
	rev *cache.RevocationStore,
	log *slog.Logger,
) *Module {
	repo := internal.NewRepository(pool)
	cacheStore := internal.NewCache(rdb)
	sessions := internal.NewSessionManager(cfg)
	svc := internal.NewService(repo, cacheStore, rev, sessions, log)

	return &Module{
		handler:  internal.NewHandler(svc),
		sessions: sessions,
		rev:      rev,
		rdb:      rdb,
		log:      log,
	}
}

// RequireSession memenuhi API: memasang validasi session pelanggan di group.
func (m *Module) RequireSession() gin.HandlerFunc {
	return m.sessions.RequireSession(m.rev)
}

// RegisterRoutes memasang seluruh rute modul table di group composition root.
func (m *Module) RegisterRoutes(g httpx.RouteGroups) {
	internal.RegisterRoutes(g, m.handler, m.rdb)
}
