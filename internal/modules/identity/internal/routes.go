package internal

import (
	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"
	"coffeeshop/internal/support/httpx"
)

// RegisterRoutes memasang rute auth di group yang sudah dipasangi auth oleh
// composition root.
func RegisterRoutes(g httpx.RouteGroups, h *Handler, rdb *config.RedisClient) {
	g.Public.POST("/auth/login", middleware.RateLimitLogin(rdb), h.Login)
	g.Staff.POST("/auth/logout", middleware.RateLimitLogout(rdb), h.Logout)
}
