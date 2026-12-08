package addon

// Addon adalah representasi add-on untuk konsumen luar sub-module.
type Addon struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Stock    int    `json:"stock"`
	IsActive bool   `json:"is_active"`
}
