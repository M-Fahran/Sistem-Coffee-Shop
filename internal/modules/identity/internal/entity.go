package internal

import "coffeeshop/internal/config"

// User adalah satu baris tabel `users` (profil lokal).
//
// Keycloak adalah sumber identitas dan role; tabel ini tetap ada karena
// orders/payment_transactions mereferensikannya lewat foreign key.
// KeycloakSub menautkan profil ini ke identitas Keycloak (claim `sub`).
type User struct {
	ID          int64
	Email       string
	Username    string
	Password    string
	Role        config.UserRole
	IsActive    bool
	KeycloakSub *string
}
