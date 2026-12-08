// Package table memiliki tabel `tables`, QR token meja, dan session pelanggan.
//
// Modul lain hanya boleh memakai permukaan publik di file ini, types.go, dan
// module.go. Isi internal/ tidak bisa diimpor dari luar modul.
package table

import (
	"github.com/gin-gonic/gin"

	"coffeeshop/internal/modules/table/internal"
)

// API adalah yang boleh dipakai modul lain dari table.
type API interface {
	// RequireSession memvalidasi session pelanggan hasil scan QR. Pasang di
	// group rute pelanggan; setelahnya meja dibaca lewat CurrentTable.
	RequireSession() gin.HandlerFunc
}

// CurrentTable mengembalikan meja milik session yang sedang berjalan.
//
// Selalu ambil meja dari sini, jangan dari body request — kalau tidak,
// pelanggan bisa memesan atas nama meja lain.
func CurrentTable(c *gin.Context) (TableRef, bool) {
	return internal.CurrentTable(c)
}
