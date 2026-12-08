package router

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/catalog"
	"coffeeshop/internal/modules/identity"
	"coffeeshop/internal/modules/ordering"
	"coffeeshop/internal/modules/table"
	"coffeeshop/internal/support/cache"
	"coffeeshop/internal/support/httpx"
)

// SetupRouter menyusun seluruh pohon rute. Composition root ada di sini:
// modul tidak membuat group atau memasang auth sendiri, mereka hanya
// mendaftarkan rutenya ke group yang sudah disiapkan.
func SetupRouter(r *gin.Engine, pool *config.Pool, rdb *config.RedisClient, cfg *config.Config) error {
	log := slog.Default()
	rev := cache.NewRevocationStore(rdb)

	// Health: DB is required; Redis down is reported as degraded, not fatal.
	r.GET("/health", healthHandler(pool, rdb))

	identityMod, err := identity.New(identity.Deps{
		Config: cfg,
		Pool:   pool,
		Redis:  rdb,
	})
	if err != nil {
		return fmt.Errorf("identity module: %w", err)
	}

	tableMod := table.NewModule(pool, rdb, cfg, rev, log)
	catalogMod := catalog.NewModule(pool, rdb)
	orderingMod := ordering.NewModule(pool, rdb, cfg, log)

	public := r.Group("/api/v1")

	// Staff: token admin/kasir. Admin adalah staff + role.
	staff := public.Group("")
	staff.Use(identityMod.RequireStaff())

	admin := staff.Group("")
	admin.Use(identityMod.RequireRole(identity.RoleAdmin))

	// Customer: session meja hasil scan QR.
	customer := public.Group("/customer")
	customer.Use(tableMod.RequireSession())

	groups := httpx.RouteGroups{
		Public:   public,
		Customer: customer,
		Staff:    staff,
		Admin:    admin,
	}

	identityMod.RegisterRoutes(groups)
	tableMod.RegisterRoutes(groups)

	catalogMod.RegisterStaffRoutes(groups.Staff, rdb)
	catalogMod.RegisterCustomerRoutes(groups.Customer, rdb)
	catalogMod.RegisterAdminRoutes(groups.Admin, rdb)

	orderingMod.RegisterRoutes(groups, rdb)

	return nil
}

// healthHandler reports DB and Redis reachability. A down database makes the
// instance unavailable; a down cache degrades it (the app serves with fail-open
// revocation), so that is 200 with status "degraded".
func healthHandler(pool *config.Pool, rdb *config.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		dbErr := pool.Ping(ctx)
		redisErr := rdb.Ping(ctx).Err()

		body := gin.H{"status": "ok", "db": "ok", "redis": "ok"}
		code := http.StatusOK

		if dbErr != nil {
			code = http.StatusServiceUnavailable
			body["status"] = "unavailable"
			body["db"] = dbErr.Error()
		}
		if redisErr != nil {
			if code == http.StatusOK {
				body["status"] = "degraded"
			}
			body["redis"] = redisErr.Error()
		}
		c.JSON(code, body)
	}
}
