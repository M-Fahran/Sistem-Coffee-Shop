package internal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/catalog/addon"
	"coffeeshop/internal/modules/catalog/category"
)

const (
	productCacheTTL    = 5 * time.Minute
	productCachePrefix = "products:"
)

type Service struct {
	repo        *Repository
	categoryAPI category.CategoryAPI
	addonAPI    addon.AddonAPI
	redisClient *config.RedisClient
}

func NewService(
	repo *Repository,
	categoryAPI category.CategoryAPI,
	addonAPI addon.AddonAPI,
	redisClient *config.RedisClient,
) *Service {
	return &Service{
		repo:        repo,
		categoryAPI: categoryAPI,
		addonAPI:    addonAPI,
		redisClient: redisClient,
	}
}

// ============================================================================
// Read
// ============================================================================

func (s *Service) GetAll(ctx context.Context, filterStatus, categoryID string) ([]Product, error) {
	cacheKey := fmt.Sprintf("%sstatus:%s:category:%s", productCachePrefix, filterStatus, categoryID)

	if cached, err := s.redisClient.Get(ctx, cacheKey).Bytes(); err == nil {
		var products []Product
		if err := json.Unmarshal(cached, &products); err == nil {
			return products, nil
		}
		_ = s.redisClient.Del(ctx, cacheKey).Err()
	} else if !errors.Is(err, config.RedisNil) {
		slog.Warn("product cache read failed", "key", cacheKey, "err", err)
	}

	products, err := s.repo.GetAll(ctx, filterStatus, categoryID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar produk: %w", err)
	}

	for i := range products {
		addons, err := s.repo.GetAddonsByProductID(ctx, products[i].ID)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil add-on produk %d: %w", products[i].ID, err)
		}
		products[i].Addons = addons
	}

	if payload, err := json.Marshal(products); err == nil {
		if err := s.redisClient.Set(ctx, cacheKey, payload, productCacheTTL).Err(); err != nil {
			slog.Warn("product cache write failed", "key", cacheKey, "err", err)
		}
	}

	return products, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (Product, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Product{}, fmt.Errorf("gagal mengambil produk (ID: %d): %w", id, err)
	}

	addons, err := s.repo.GetAddonsByProductID(ctx, id)
	if err != nil {
		return Product{}, fmt.Errorf("gagal mengambil add-on produk %d: %w", id, err)
	}
	p.Addons = addons

	return p, nil
}

// ============================================================================
// Write
// ============================================================================

func (s *Service) Create(ctx context.Context, req CreateRequest) (int64, error) {
	// Validasi kategori lewat API publik — bukan repo langsung.
	if _, err := s.categoryAPI.GetByID(ctx, req.CategoryID); err != nil {
		return 0, fmt.Errorf("kategori dengan ID %d tidak valid/tidak ditemukan", req.CategoryID)
	}

	// Validasi setiap addon ID lewat addon API.
	for _, addonID := range req.AddonID {
		if _, err := s.addonAPI.GetByID(ctx, addonID); err != nil {
			return 0, fmt.Errorf("add-on dengan ID %d tidak valid/tidak ditemukan", addonID)
		}
	}

	product := Product{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		BasePrice:  req.Price,
		Stock:      req.Stock,
		IsActive:   true,
	}

	newID, err := s.repo.Create(ctx, &product)
	if err != nil {
		return 0, fmt.Errorf("gagal menyimpan produk ke database: %w", err)
	}

	if len(req.AddonID) > 0 {
		if err := s.repo.SyncAddons(ctx, newID, req.AddonID); err != nil {
			return newID, fmt.Errorf("produk berhasil dibuat namun gagal menambahkan addOn: %w", err)
		}
	}

	s.invalidateCache(ctx)
	return newID, nil
}

func (s *Service) Update(ctx context.Context, id int64, req UpdateRequest) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("produk dengan ID %d tidak ditemukan: %w", id, err)
	}

	// Kalau ganti kategori, validasi kategori baru ada.
	if req.CategoryID != nil {
		if _, err := s.categoryAPI.GetByID(ctx, *req.CategoryID); err != nil {
			return fmt.Errorf("kategori dengan ID %d tidak valid/tidak ditemukan", *req.CategoryID)
		}
		existing.CategoryID = *req.CategoryID
	}

	// Validasi addon baru (kalau ada).
	for _, addonID := range req.AddonID {
		if _, err := s.addonAPI.GetByID(ctx, addonID); err != nil {
			return fmt.Errorf("add-on dengan ID %d tidak valid/tidak ditemukan", addonID)
		}
	}

	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Price != nil {
		existing.BasePrice = *req.Price
	}
	if req.Stock != nil {
		existing.Stock = *req.Stock
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, &existing); err != nil {
		return fmt.Errorf("gagal mengupdate produk (ID: %d): %w", id, err)
	}

	// AddonID == nil → tidak diubah.
	// AddonID == [] → hapus semua mapping.
	if req.AddonID != nil {
		if err := s.repo.SyncAddons(ctx, id, req.AddonID); err != nil {
			return fmt.Errorf("gagal sinkron addOn: %w", err)
		}
	}

	s.invalidateCache(ctx)
	return nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("gagal menghapus produk (ID: %d): %w", id, err)
	}
	s.invalidateCache(ctx)
	return nil
}

// invalidateCache membuang seluruh varian cache daftar produk.
//
// SCAN dipakai (bukan KEYS) supaya tidak memblokir Redis.
func (s *Service) invalidateCache(ctx context.Context) {
	iter := s.redisClient.Scan(ctx, 0, productCachePrefix+"*", 100).Iterator()

	keys := make([]string, 0, 16)
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		slog.Warn("product cache scan failed", "err", err)
		return
	}
	if len(keys) == 0 {
		return
	}
	if err := s.redisClient.Del(ctx, keys...).Err(); err != nil {
		slog.Warn("product cache invalidate failed", "count", len(keys), "err", err)
	}
}
