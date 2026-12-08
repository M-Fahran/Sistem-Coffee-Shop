// Package category adalah sub-module catalog untuk kategori produk.
//
// Modul lain HANYA boleh mengimpor file ini (api.go) dan types.go.
package category

import (
	"context"
	"errors"
)

// ErrCategoryNotFound dikembalikan GetByID jika kategori tidak ada.
// Diekspos supaya sub-module lain bisa errors.Is.
var ErrCategoryNotFound = errors.New("kategori tidak ditemukan")

// CategoryAPI adalah kontrak publik sub-module category.
//
// Dipakai product untuk validasi category_id saat create/update produk.
type CategoryAPI interface {
	// GetByID mengembalikan kategori atau ErrCategoryNotFound.
	GetByID(ctx context.Context, id int64) (Category, error)

	// GetAll mengembalikan seluruh kategori.
	GetAll(ctx context.Context) ([]Category, error)
}
