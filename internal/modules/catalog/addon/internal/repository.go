package internal

import (
	"context"
	"errors"

	"coffeeshop/internal/config"
)

type Repository struct {
	db *config.Pool
}

func NewRepository(db *config.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, a *Addon) error {
	const query = `
		INSERT INTO product_addons (name, price, stock, is_active)
		VALUES ($1, $2, $3, $4) RETURNING id`
	return r.db.QueryRow(ctx, query, a.Name, a.Price, a.Stock, a.IsActive).Scan(&a.ID)
}

func (r *Repository) GetAll(ctx context.Context) ([]Addon, error) {
	const query = `SELECT id, name, price, stock, is_active FROM product_addons ORDER BY id`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addons := make([]Addon, 0, 8)
	for rows.Next() {
		var a Addon
		if err := rows.Scan(&a.ID, &a.Name, &a.Price, &a.Stock, &a.IsActive); err != nil {
			return nil, err
		}
		addons = append(addons, a)
	}
	return addons, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (Addon, error) {
	const query = `SELECT id, name, price, stock, is_active FROM product_addons WHERE id = $1`

	var a Addon
	err := r.db.QueryRow(ctx, query, id).Scan(&a.ID, &a.Name, &a.Price, &a.Stock, &a.IsActive)
	if err != nil {
		if errors.Is(err, config.ErrNoRows) {
			return a, ErrAddOnNotFound
		}
		return a, err
	}
	return a, nil
}

func (r *Repository) Update(ctx context.Context, a *Addon) error {
	const query = `
		UPDATE product_addons
		SET name = $1, price = $2, stock = $3, is_active = $4
		WHERE id = $5`

	tag, err := r.db.Exec(ctx, query, a.Name, a.Price, a.Stock, a.IsActive, a.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAddOnNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM product_addons WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAddOnNotFound
	}
	return nil
}
