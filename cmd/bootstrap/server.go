package bootstrap

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"
	"coffeeshop/internal/router"
	"coffeeshop/internal/support/exception"
)

// HTTP server timeout constants.
// These prevent slowloris attacks, hung connections, and resource leaks.
const (
	httpReadHeaderTimeout = 5 * time.Second
	httpReadTimeout       = 10 * time.Second
	httpWriteTimeout      = 15 * time.Second
	httpIdleTimeout       = 60 * time.Second
)

// buildHTTPServer constructs the HTTP server with all middleware and routes.
// The returned *http.Server is ready to ListenAndServe. Wiring errors (for
// example a module refused to start) are returned, not swallowed.
func buildHTTPServer(cfg *config.Config, deps *dependencies) (*http.Server, error) {
	// Set Gin mode based on environment
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Validator setup — pakai json tag name di error messages
	exception.RegisterJSONTagName()

	// gin.New(): routing only; logging is the structured AccessLog below.
	route := gin.New()
	route.Use(
		middleware.RequestID(),
		exception.Recovery(),
		middleware.AccessLog(slog.Default()),
		exception.ErrorHandler(),
	)

	// Wire routes
	if err := router.SetupRouter(route, deps.pool, deps.rdb, cfg); err != nil {
		return nil, err
	}

	// HTTP server with security timeouts
	return &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           route,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
		IdleTimeout:       httpIdleTimeout,
	}, nil
}
