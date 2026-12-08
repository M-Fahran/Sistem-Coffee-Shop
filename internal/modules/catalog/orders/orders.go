// Package orders adalah permukaan catalog untuk modul ordering: mengunci
// produk, mengurangi stok, mengembalikan stok.
//
// Semua fungsi memakai pgx.Tx milik pemanggil dan TIDAK membuka transaksi
// sendiri, supaya harga, stok, dan pesanan commit bersama atau batal bersama.
// Stok hanya satu angka per produk, tanpa riwayat pergerakan (bukan inventory).
package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"coffeeshop/internal/support/exception"
)

type Addon struct {
	ID    int64
	Name  string
	Price int64
}

// Product adalah produk terkunci untuk satu transaksi pesanan, beserta
// add-on yang sah baginya.
type Product struct {
	ID     int64
	Name   string
	Price  int64
	Stock  int
	Addons map[int64]Addon // addon id -> addon
}

type StockLine struct {
	ProductID int64
	Quantity  int
}

// UnavailableError: produk tidak ada atau nonaktif (sengaja tidak dibedakan).
type UnavailableError struct{ ProductID int64 }

func (e *UnavailableError) Error() string {
	return fmt.Sprintf("catalog: product %d is not available", e.ProductID)
}

// ErrStockChanged: stok berubah di antara pengecekan dan pengurangan.
var ErrStockChanged = errors.New("catalog: stock changed")

// API adalah yang dipakai ordering.
type API interface {
	// LockForOrder mengunci produk aktif (urut id) dan mengembalikannya
	// beserta add-on sahnya. Error: *UnavailableError.
	LockForOrder(ctx context.Context, tx pgx.Tx, productIDs []int64) (map[int64]Product, error)

	// DecreaseStock mengurangi stok. Error: ErrStockChanged.
	DecreaseStock(ctx context.Context, tx pgx.Tx, lines []StockLine) error

	// RestoreStock mengembalikan stok saat pesanan dibatalkan.
	RestoreStock(ctx context.Context, tx pgx.Tx, lines []StockLine) error
}

// New membuat API. Tidak butuh dependensi karena semuanya berjalan di tx pemanggil.
func New() API { return service{} }

type service struct{}

// LockForOrder: ORDER BY id mencegah deadlock antar transaksi yang mengunci
// produk sama dengan urutan berbeda. Add-on sah dipakai memastikan add-on
// yang diminta memang terdaftar untuk produk itu.
func (service) LockForOrder(ctx context.Context, tx pgx.Tx, ids []int64) (map[int64]Product, error) {
	const productQuery = `
		SELECT id, name, base_price, stock
		FROM products
		WHERE id = ANY($1) AND is_active = TRUE
		ORDER BY id
		FOR UPDATE`

	rows, err := tx.Query(ctx, productQuery, ids)
	if err != nil {
		return nil, exception.Internal(fmt.Errorf("lock products: %w", err))
	}
	defer rows.Close()

	products := make(map[int64]Product, len(ids))
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, exception.Internal(fmt.Errorf("lock products scan: %w", err))
		}
		p.Addons = make(map[int64]Addon, 4)
		products[p.ID] = p
	}
	if err := rows.Err(); err != nil {
		return nil, exception.Internal(fmt.Errorf("lock products rows: %w", err))
	}
	rows.Close() // wajib sebelum query berikutnya di koneksi yang sama

	for _, id := range ids {
		if _, ok := products[id]; !ok {
			return nil, &UnavailableError{ProductID: id}
		}
	}

	const addonQuery = `
		SELECT pam.product_id, pa.id, pa.name, pa.price
		FROM product_addon_map pam
		JOIN product_addons pa ON pa.id = pam.product_addon_id
		WHERE pam.product_id = ANY($1) AND pa.is_active = TRUE`

	addonRows, err := tx.Query(ctx, addonQuery, ids)
	if err != nil {
		return nil, exception.Internal(fmt.Errorf("load addons: %w", err))
	}
	defer addonRows.Close()

	for addonRows.Next() {
		var (
			productID int64
			a         Addon
		)
		if err := addonRows.Scan(&productID, &a.ID, &a.Name, &a.Price); err != nil {
			return nil, exception.Internal(fmt.Errorf("load addons scan: %w", err))
		}
		products[productID].Addons[a.ID] = a
	}
	if err := addonRows.Err(); err != nil {
		return nil, exception.Internal(fmt.Errorf("load addons rows: %w", err))
	}

	return products, nil
}

// DecreaseStock: syarat stock >= qty diulang di WHERE sebagai jaring pengaman.
func (service) DecreaseStock(ctx context.Context, tx pgx.Tx, lines []StockLine) error {
	const query = `
		UPDATE products
		SET stock = stock - $1, updated_at = now()
		WHERE id = $2 AND stock >= $1`

	needed := aggregate(lines)

	batch := &pgx.Batch{}
	for productID, qty := range needed {
		batch.Queue(query, qty, productID)
	}

	results := tx.SendBatch(ctx, batch)
	for range needed {
		tag, err := results.Exec()
		if err != nil {
			_ = results.Close()
			return exception.Internal(fmt.Errorf("decrease stock: %w", err))
		}
		if tag.RowsAffected() == 0 {
			_ = results.Close()
			return ErrStockChanged
		}
	}
	if err := results.Close(); err != nil {
		return exception.Internal(fmt.Errorf("close stock batch: %w", err))
	}
	return nil
}

// RestoreStock: produk yang sudah dihapus tidak ada di tabel, terlewat sendiri.
func (service) RestoreStock(ctx context.Context, tx pgx.Tx, lines []StockLine) error {
	if len(lines) == 0 {
		return nil
	}

	const query = `
		UPDATE products p
		SET stock = p.stock + v.qty::int, updated_at = now()
		FROM unnest($1::bigint[], $2::bigint[]) AS v(id, qty)
		WHERE p.id = v.id`

	needed := aggregate(lines)
	ids := make([]int64, 0, len(needed))
	qtys := make([]int64, 0, len(needed))
	for productID, qty := range needed {
		ids = append(ids, productID)
		qtys = append(qtys, int64(qty))
	}

	if _, err := tx.Exec(ctx, query, ids, qtys); err != nil {
		return exception.Internal(fmt.Errorf("restore stock: %w", err))
	}
	return nil
}

func aggregate(lines []StockLine) map[int64]int {
	needed := make(map[int64]int, len(lines))
	for _, l := range lines {
		needed[l.ProductID] += l.Quantity
	}
	return needed
}
