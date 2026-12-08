package internal

import (
	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	g.GET("/categories", middleware.RateLimitGet(rdb), h.GetAll)
}

func RegisterAdminRoutes(g *gin.RouterGroup, rdb *config.RedisClient, h *Handler) {
	categories := g.Group("/categories")
	{
		categories.POST("", middleware.RateLimitCreate(rdb), h.Create)
		categories.PUT("/:id", middleware.RateLimitUpdate(rdb), h.Update)
		categories.DELETE("/:id", middleware.RateLimitDelete(rdb), h.Delete)
	}
}
