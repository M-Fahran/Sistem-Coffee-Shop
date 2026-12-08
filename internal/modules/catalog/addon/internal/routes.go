package internal

import (
	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterStaffRoutes — addon tidak punya route staff khusus.
// Semua route addon ada di admin (sesuai router lama).
func RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	_ = g
	_ = rdb
	_ = h
}

func RegisterAdminRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	addons := g.Group("/product-addons")
	{
		addons.GET("", middleware.RateLimitGet(rdb), h.GetAll)
		addons.POST("", middleware.RateLimitCreate(rdb), h.Create)
		addons.PUT("/:id", middleware.RateLimitUpdate(rdb), h.Update)
		addons.DELETE("/:id", middleware.RateLimitDelete(rdb), h.Delete)
	}
}
