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

// GetUserByEmail mengembalikan error mentah dari pgx; pemanggil membedakan
// "tidak ada" lewat errors.Is(err, config.ErrNoRows).
func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	const query = `SELECT id, email, username, password, role, is_active
	               FROM users WHERE email = $1`

	var user User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Password,
		&user.Role,
		&user.IsActive,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
