package category

import (
	"context"
	"errors"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/catalog/category/internal"

	"github.com/gin-gonic/gin"
)

// Module adalah handle sub-module category.
type Module struct {
	handler *internal.Handler
	api     CategoryAPI
}

// NewModule merakit sub-module category.
func NewModule(pool *config.Pool) *Module {
	repo := internal.NewRepository(pool)
	svc := internal.NewService(repo)
	h := internal.NewHandler(svc)

	return &Module{
		handler: h,
		api:     &apiAdapter{svc: svc},
	}
}

// API mengembalikan kontrak publik untuk sub-module lain (product).
func (m *Module) API() CategoryAPI {
	return m.api
}

// RegisterStaffRoutes memasang route read-only untuk staff.
func (m *Module) RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	internal.RegisterStaffRoutes(g, rdb, m.handler)
}

// RegisterAdminRoutes memasang route CRUD khusus admin.
func (m *Module) RegisterAdminRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	internal.RegisterAdminRoutes(g, rdb, m.handler)
}

// ============================================================================
// Adapter: internal.Category → category.Category (publik)
// ============================================================================

type apiAdapter struct {
	svc *internal.Service
}

func (a *apiAdapter) GetByID(ctx context.Context, id int64) (Category, error) {
	c, err := a.svc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, internal.ErrCategoryNotFound) {
			return Category{}, ErrCategoryNotFound
		}
		return Category{}, err
	}
	return Category{ID: c.ID, Name: c.Name}, nil
}

func (a *apiAdapter) GetAll(ctx context.Context) ([]Category, error) {
	list, err := a.svc.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Category, len(list))
	for i, c := range list {
		out[i] = Category{ID: c.ID, Name: c.Name}
	}
	return out, nil
}
