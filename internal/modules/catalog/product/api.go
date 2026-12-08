// Package product adalah sub-module catalog untuk produk.
//
// Modul lain HANYA boleh mengimpor file ini (api.go) dan types.go.
package product

import (
	"context"
	"errors"
)

// ErrProductNotFound dikembalikan GetByID jika produk tidak ada.
var ErrProductNotFound = errors.New("produk tidak ditemukan")

// ProductAPI adalah kontrak publik sub-module product.
//
// Dipakai ordering untuk validasi product_id saat membuat order.
type ProductAPI interface {
	// GetByID mengembalikan produk (dengan add-on) atau ErrProductNotFound.
	GetByID(ctx context.Context, id int64) (Product, error)

	// GetAllActive mengembalikan produk aktif untuk menu pelanggan.
	GetAllActive(ctx context.Context, categoryID string) ([]Product, error)
}
