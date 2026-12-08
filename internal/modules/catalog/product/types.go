package product

// Product adalah representasi produk untuk konsumen luar sub-module.
type Product struct {
	ID         int64   `json:"id"`
	CategoryID int64   `json:"category_id"`
	Name       string  `json:"name"`
	BasePrice  int64   `json:"base_price"`
	Stock      int     `json:"stock"`
	IsActive   bool    `json:"is_active"`
	Addons     []Addon `json:"addons,omitempty"`
}

// Addon adalah representasi add-on yang menempel pada produk.
type Addon struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Stock    int    `json:"stock"`
	IsActive bool   `json:"is_active"`
}
