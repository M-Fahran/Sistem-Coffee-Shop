package internal

import (
	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"
	"coffeeshop/internal/support/httpx"
)

// RegisterRoutes memasang semua rute modul table di group yang sudah dipasangi
// auth oleh composition root.
func RegisterRoutes(g httpx.RouteGroups, h *Handler, rdb *config.RedisClient) {
	// Penukaran QR token → session pelanggan.
	g.Public.POST("/qr/:token/session", middleware.RateLimitPublic(rdb), h.CreateSession)

	// Kasir mengosongkan meja — memutus session pelanggan yang sudah pergi.
	// Sengaja bukan admin-only: ini operasi harian kasir.
	g.Staff.POST("/tables/:id/end-sessions", middleware.RateLimitUpdate(rdb), h.EndSessions)

	tables := g.Admin.Group("/tables")
	{
		tables.GET("", middleware.RateLimitGet(rdb), h.List)
		tables.GET("/:id", middleware.RateLimitGet(rdb), h.GetByID)
		tables.POST("", middleware.RateLimitCreate(rdb), h.Create)
		tables.PATCH("/:id", middleware.RateLimitUpdate(rdb), h.Update)
		tables.DELETE("/:id", middleware.RateLimitDelete(rdb), h.Delete)

		// Pemulihan kalau stiker QR bocor: token baru + semua session dicabut.
		tables.POST("/:id/rotate-qr", middleware.RateLimitUpdate(rdb), h.RotateQR)
	}
}
