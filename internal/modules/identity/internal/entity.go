package internal

import "coffeeshop/internal/config"

// User adalah satu baris tabel `users`.
//
// Role disimpan sebagai SMALLINT di database dan dibaca lewat config.UserRole
// (Scan/Value): 1=admin, 2=cashier.
type User struct {
	ID       int64
	Email    string
	Username string
	Password string
	Role     config.UserRole
	IsActive bool
}
