// Package catalog adalah composition root untuk modul catalog.
//
// Modul catalog terdiri dari tiga sub-module: category, addon, product.
// Ketiganya punya boundary keras lewat internal/ masing-masing. Komunikasi
// lintas sub-module HANYA lewat api.go yang bersangkutan.
package catalog

import (
	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/catalog/addon"
	"coffeeshop/internal/modules/catalog/category"
	"coffeeshop/internal/modules/catalog/product"

	"github.com/gin-gonic/gin"
)

// Module adalah handle modul catalog.
type Module struct {
	Category *category.Module
	Product  *product.Module
	Addon    *addon.Module
}

// NewModule merakit semua sub-module catalog.
//
// Urutan wiring penting: category & addon dibangun dulu, lalu product
// menerima API keduanya.
func NewModule(pool *config.Pool, rdb *config.RedisClient) *Module {
	categoryMod := category.NewModule(pool)
	addonMod := addon.NewModule(pool)
	productMod := product.NewModule(pool, rdb, categoryMod.API(), addonMod.API())

	return &Module{
		Category: categoryMod,
		Product:  productMod,
		Addon:    addonMod,
	}
}

// RegisterStaffRoutes memasang route read-only untuk staff (kasir & admin).
func (m *Module) RegisterStaffRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	m.Category.RegisterStaffRoutes(g, rdb)
	m.Product.RegisterStaffRoutes(g, rdb)
	m.Addon.RegisterStaffRoutes(g, rdb)
}

// RegisterCustomerRoutes memasang route menu untuk pelanggan.
func (m *Module) RegisterCustomerRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	m.Product.RegisterCustomerRoutes(g, rdb)
}

// RegisterAdminRoutes memasang route CRUD khusus admin.
func (m *Module) RegisterAdminRoutes(g *gin.RouterGroup, rdb *config.RedisClient) {
	m.Category.RegisterAdminRoutes(g, rdb)
	m.Product.RegisterAdminRoutes(g, rdb)
	m.Addon.RegisterAdminRoutes(g, rdb)
}
