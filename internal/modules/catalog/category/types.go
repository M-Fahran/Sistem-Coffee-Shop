package category

// Category adalah representasi kategori untuk konsumen luar sub-module.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
