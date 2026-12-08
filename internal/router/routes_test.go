package router_test

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"coffeeshop/internal/config"
	"coffeeshop/internal/router"
)

// TestSetupRouterComposes verifies the composition root wires every module
// without a duplicate-route panic and mounts the expected groups. The pool and
// client are constructed but never used, so no database or Redis is required.
func TestSetupRouterComposes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://u:p@127.0.0.1:5432/db")
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	defer pool.Close()

	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"})
	defer rdb.Close()

	cfg := &config.Config{}
	cfg.App.Env = "test"
	cfg.JWT.Secret = "test-secret"
	cfg.JWT.Issuer = "test-issuer"
	cfg.JWT.Audience = "test-audience"
	cfg.JWT.AccessExpireMinute = 15

	r := gin.New()
	if err := router.SetupRouter(r, pool, rdb, cfg); err != nil {
		t.Fatalf("SetupRouter: %v", err)
	}

	registered := make(map[string]bool)
	for _, route := range r.Routes() {
		registered[route.Method+" "+route.Path] = true
	}

	want := []string{
		"POST /api/v1/auth/login",
		"POST /api/v1/qr/:token/session",
		"GET /api/v1/tables",
		"POST /api/v1/tables",
		"GET /api/v1/customer/menu",
		"GET /api/v1/orders",
		"POST /api/v1/products",
	}
	for _, route := range want {
		if !registered[route] {
			t.Errorf("route not registered: %s", route)
		}
	}
}
