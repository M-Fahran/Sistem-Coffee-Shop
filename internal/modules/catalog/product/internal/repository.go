package internal

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"coffeeshop/internal/config"
)

type Repository struct {
	db *config.Pool
}

func NewRepository(db *config.Pool) *Repository {
	return &Repository{db: db}
}

// ============================================================================
// Read
// ============================================================================

func (r *Repository) GetAll(ctx context.Context, filterStatus, categoryID string) ([]Product, error) {
	query := `
		SELECT id, category_id, name, base_price, stock, is_active, created_at, updated_at
		FROM products`

	var (
		conditions []string
		args       []any
		argIdx     = 1
	)

	if categoryID != "" {
		parsed, err := strconv.ParseInt(categoryID, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("category_id harus berupa angka: %q", categoryID)
		}
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", argIdx))
		args = append(args, parsed)
		argIdx++
	}

	switch filterStatus {
	case "true":
		conditions = append(conditions, "is_active = TRUE")
	case "false":
		conditions = append(conditions, "is_active = FALSE")
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY id DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]Product, 0, 32)
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.ID, &p.CategoryID, &p.Name, &p.BasePrice,
			&p.Stock, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (Product, error) {
	const query = `
		SELECT id, category_id, name, base_price, stock, is_active, created_at, updated_at
		FROM products WHERE id = $1`

	var p Product
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.CategoryID, &p.Name, &p.BasePrice,
		&p.Stock, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, config.ErrNoRows) {
			return p, ErrProductNotFound
		}
		return p, err
	}
	return p, nil
}

// GetAddonsByProductID mengambil add-on yang terhubung ke produk lewat tabel
// pivot product_addon_map. Tabel pivot dimiliki product.
func (r *Repository) GetAddonsByProductID(ctx context.Context, productID int64) ([]Addon, error) {
	const query = `
		SELECT pa.id, pa.name, pa.price, pa.stock, pa.is_active
		FROM product_addons pa
		JOIN product_addon_map pam ON pa.id = pam.product_addon_id
		WHERE pam.product_id = $1
		ORDER BY pa.id`

	rows, err := r.db.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addons := make([]Addon, 0, 4)
	for rows.Next() {
		var a Addon
		if err := rows.Scan(&a.ID, &a.Name, &a.Price, &a.Stock, &a.IsActive); err != nil {
			return nil, err
		}
		addons = append(addons, a)
	}
	return addons, rows.Err()
}

// ============================================================================
// Write
// ============================================================================

func (r *Repository) Create(ctx context.Context, p *Product) (int64, error) {
	const query = `
		INSERT INTO products (category_id, name, base_price, stock, is_active)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`

	var newID int64
	err := r.db.QueryRow(ctx, query,
		p.CategoryID, p.Name, p.BasePrice, p.Stock, p.IsActive,
	).Scan(&newID)
	if err != nil {
		return 0, err
	}
	return newID, nil
}

func (r *Repository) Update(ctx context.Context, p *Product) error {
	const query = `
		UPDATE products
		SET category_id = $1, name = $2, base_price = $3, stock = $4,
		    is_active = $5, updated_at = now()
		WHERE id = $6`

	tag, err := r.db.Exec(ctx, query,
		p.CategoryID, p.Name, p.BasePrice, p.Stock, p.IsActive, p.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM products WHERE id = $1`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
}

// SyncAddons mengganti seluruh pemetaan add-on sebuah produk dalam satu
// transaksi. Kalau insert gagal di tengah, pemetaan lama tidak ikut hilang.
func (r *Repository) SyncAddons(ctx context.Context, productID int64, addonIDs []int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx,
		`DELETE FROM product_addon_map WHERE product_id = $1`, productID,
	); err != nil {
		return err
	}

	for _, addonID := range addonIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO product_addon_map (product_id, product_addon_id) VALUES ($1, $2)`,
			productID, addonID,
		); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
