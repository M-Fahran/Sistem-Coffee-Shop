// Package identity memiliki tabel `users`, login staff, dan token staff.
//
// Modul lain hanya boleh memakai permukaan publik di file ini, types.go, dan
// module.go. Isi internal/ tidak bisa diimpor dari luar modul.
package identity

import (
	"github.com/gin-gonic/gin"

	"coffeeshop/internal/modules/identity/internal"
)

// API adalah yang boleh dipakai modul lain dari identity.
type API interface {
	// RequireStaff memvalidasi access token admin/kasir. Pasang di group
	// rute staff.
	RequireStaff() gin.HandlerFunc

	// RequireRole membatasi akses ke role tertentu. Harus dipasang setelah
	// RequireStaff.
	RequireRole(roles ...Role) gin.HandlerFunc
}

// UserID mengembalikan id staff yang sedang login (dari token, bukan body).
func UserID(c *gin.Context) (int64, bool) { return internal.UserID(c) }

// RoleName mengembalikan nama role staff yang sedang login ("admin"/"cashier").
func RoleName(c *gin.Context) (string, bool) { return internal.RoleName(c) }
