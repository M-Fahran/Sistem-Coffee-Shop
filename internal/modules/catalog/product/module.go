package product

import (
	"context"
	"errors"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/catalog/addon"
	"coffeeshop/internal/modules/catalog/category"
	"coffeeshop/internal/modules/catalog/product/internal"

	"github.com/gin-gonic/gin"
)

type Module struct {
	handler *internal.Handler
	api     ProductAPI
}

// NewModule merakit sub-module product.
//
// Dependency eksplisit: product butuh category API & addon API.
// Tidak boleh impor internal keduanya.
func NewModule(
	pool *config.Pool,
	rdb *config.RedisClient,
	categoryAPI category.CategoryAPI,
	addonAPI addon.AddonAPI,
) *Module {
	repo := internal.NewRepository(pool)
	svc := internal.NewService(repo, categoryAPI, addonAPI, rdb)
	h := internal.NewHandler(svc)

	return &Module{
		handler: h,
		api:     &apiAdapter{svc: svc},
	}
}

func (m *Module) API() ProductAPI {
	return m.api
}

func (m *Module) RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	internal.RegisterStaffRoutes(g, rdb, m.handler)
}

func (m *Module) RegisterCustomerRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	internal.RegisterCustomerRoutes(g, rdb, m.handler)
}

func (m *Module) RegisterAdminRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	internal.RegisterAdminRoutes(g, rdb, m.handler)
}

// ============================================================================
// Adapter
// ============================================================================

type apiAdapter struct {
	svc *internal.Service
}

func (a *apiAdapter) GetByID(ctx context.Context, id int64) (Product, error) {
	p, err := a.svc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, internal.ErrProductNotFound) {
			return Product{}, ErrProductNotFound
		}
		return Product{}, err
	}
	return toPublic(p), nil
}

func (a *apiAdapter) GetAllActive(ctx context.Context, categoryID string) ([]Product, error) {
	list, err := a.svc.GetAll(ctx, "true", categoryID)
	if err != nil {
		return nil, err
	}
	out := make([]Product, len(list))
	for i, p := range list {
		out[i] = toPublic(p)
	}
	return out, nil
}

func toPublic(p internal.Product) Product {
	addons := make([]Addon, len(p.Addons))
	for i, x := range p.Addons {
		addons[i] = Addon{
			ID: x.ID, Name: x.Name, Price: x.Price,
			Stock: x.Stock, IsActive: x.IsActive,
		}
	}
	return Product{
		ID:         p.ID,
		CategoryID: p.CategoryID,
		Name:       p.Name,
		BasePrice:  p.BasePrice,
		Stock:      p.Stock,
		IsActive:   p.IsActive,
		Addons:     addons,
	}
}
