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

func (r *Repository) GetAll(ctx context.Context) ([]Category, error) {
	const query = `SELECT id, name FROM categories ORDER BY id`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]Category, 0, 16)
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (Category, error) {
	const query = `SELECT id, name FROM categories WHERE id = $1`

	var c Category
	err := r.db.QueryRow(ctx, query, id).Scan(&c.ID, &c.Name)
	if err != nil {
		if errors.Is(err, config.ErrNoRows) {
			return c, ErrCategoryNotFound
		}
		return c, err
	}
	return c, nil
}

func (r *Repository) Create(ctx context.Context, c *Category) error {
	const query = `INSERT INTO categories (name) VALUES ($1) RETURNING id`
	return r.db.QueryRow(ctx, query, c.Name).Scan(&c.ID)
}

func (r *Repository) Update(ctx context.Context, c *Category) error {
	const query = `UPDATE categories SET name = $1 WHERE id = $2`

	tag, err := r.db.Exec(ctx, query, c.Name, c.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM categories WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCategoryNotFound
	}
	return nil
}
