// Package identity memiliki tabel `users`, login staff, dan token staff.
//
// Modul lain hanya boleh memakai permukaan publik di file ini, api.go, dan
// module.go. Isi internal/ tidak bisa diimpor dari luar modul.
package identity

import "coffeeshop/internal/config"

// Role adalah role staff. Alias ke config.UserRole supaya pemanggil tidak
// perlu mengimpor config hanya untuk menyebut "admin".
type Role = config.UserRole

const (
	RoleAdmin   = config.UserRoleAdmin
	RoleCashier = config.UserRoleCashier
)
