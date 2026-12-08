// Package addon adalah sub-module catalog untuk add-on produk.
//
// Modul lain HANYA boleh mengimpor file ini (api.go) dan types.go.
package addon

import (
	"context"
	"errors"
)

// ErrAddOnNotFound dikembalikan GetByID jika add-on tidak ada.
var ErrAddOnNotFound = errors.New("add-on tidak ditemukan")

// AddonAPI adalah kontrak publik sub-module addon.
//
// Dipakai product untuk validasi addon_id.
type AddonAPI interface {
	GetByID(ctx context.Context, id int64) (Addon, error)
	GetAll(ctx context.Context) ([]Addon, error)
}
