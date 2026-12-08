package internal

import (
	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterStaffRoutes memasang route read-only untuk staff (kasir & admin).
func RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	g.GET("/products", middleware.RateLimitGet(rdb), h.GetAll)
}

// RegisterCustomerRoutes memasang route menu pelanggan.
func RegisterCustomerRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	g.GET("/menu", middleware.RateLimitGet(rdb), h.GetAll)
}

// RegisterAdminRoutes memasang route CRUD produk khusus admin.
func RegisterAdminRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	products := g.Group("/products")
	{
		products.POST("", middleware.RateLimitCreate(rdb), h.Create)
		products.PUT("/:id", middleware.RateLimitUpdate(rdb), h.Update)
		products.DELETE("/:id", middleware.RateLimitDelete(rdb), h.Delete)
	}
}
