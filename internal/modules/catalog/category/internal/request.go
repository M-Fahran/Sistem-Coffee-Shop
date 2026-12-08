package internal

// Request adalah input HTTP untuk create/update kategori.
type Request struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
}
