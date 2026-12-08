package internal

import "time"

// Product adalah entitas domain, dipakai hanya di dalam sub-module.
type Product struct {
	ID         int64     `json:"id"`
	CategoryID int64     `json:"category_id"`
	Name       string    `json:"name"`
	BasePrice  int64     `json:"base_price"`
	Stock      int       `json:"stock"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Addons     []Addon   `json:"addons,omitempty"`
}

// Addon adalah entitas add-on seperti yang terlihat dari sisi product
// (read-only). Insert/update add-on dilakukan sub-module addon.
type Addon struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Stock    int    `json:"stock"`
	IsActive bool   `json:"is_active"`
}
