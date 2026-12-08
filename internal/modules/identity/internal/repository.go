package internal

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository memegang seluruh SQL untuk tabel `users`.
type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const userColumns = `id, email, username, password, role, is_active, keycloak_sub`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*User, error) {
	var u User
	err := row.Scan(
		&u.ID, &u.Email, &u.Username, &u.Password,
		&u.Role, &u.IsActive, &u.KeycloakSub,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetByEmail mengembalikan error mentah dari pgx; pemanggil membedakan
// "tidak ada" lewat errors.Is(err, config.ErrNoRows).
func (r *Repository) GetByEmail(ctx context.Context, email string) (*User, error) {
	return scanUser(r.db.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

// GetByKeycloakSub mencari profil lewat identitas Keycloak yang sudah ditautkan.
func (r *Repository) GetByKeycloakSub(ctx context.Context, sub string) (*User, error) {
	return scanUser(r.db.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE keycloak_sub = $1`, sub))
}

// LinkKeycloakSub menautkan profil lokal ke identitas Keycloak. Idempoten.
func (r *Repository) LinkKeycloakSub(ctx context.Context, userID int64, sub string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET keycloak_sub = $1, updated_at = now()
		 WHERE id = $2 AND keycloak_sub IS NULL`, sub, userID)
	return err
}
