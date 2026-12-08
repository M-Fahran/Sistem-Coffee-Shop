package addon

import (
	"context"
	"errors"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/catalog/addon/internal"

	"github.com/gin-gonic/gin"
)

type Module struct {
	handler *internal.Handler
	api     AddonAPI
}

func NewModule(pool *config.Pool) *Module {
	repo := internal.NewRepository(pool)
	svc := internal.NewService(repo)
	h := internal.NewHandler(svc)

	return &Module{
		handler: h,
		api:     &apiAdapter{svc: svc},
	}
}

func (m *Module) API() AddonAPI {
	return m.api
}

func (m *Module) RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	internal.RegisterStaffRoutes(g, rdb, m.handler)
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

func (a *apiAdapter) GetByID(ctx context.Context, id int64) (Addon, error) {
	x, err := a.svc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, internal.ErrAddOnNotFound) {
			return Addon{}, ErrAddOnNotFound
		}
		return Addon{}, err
	}
	return Addon{ID: x.ID, Name: x.Name, Price: x.Price, Stock: x.Stock, IsActive: x.IsActive}, nil
}

func (a *apiAdapter) GetAll(ctx context.Context) ([]Addon, error) {
	list, err := a.svc.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Addon, len(list))
	for i, x := range list {
		out[i] = Addon{ID: x.ID, Name: x.Name, Price: x.Price, Stock: x.Stock, IsActive: x.IsActive}
	}
	return out, nil
}
