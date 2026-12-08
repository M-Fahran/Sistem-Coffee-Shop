package internal

type CreateRequest struct {
	Name     string `json:"name"      binding:"required,min=1,max=100"`
	Price    int64  `json:"price"     binding:"gte=0"`
	Stock    int    `json:"stock"     binding:"gte=0"`
	IsActive *bool  `json:"is_active"`
}

type UpdateRequest struct {
	Name     *string `json:"name"      binding:"omitempty,min=1,max=100"`
	Price    *int64  `json:"price"     binding:"omitempty,gte=0"`
	Stock    *int    `json:"stock"     binding:"omitempty,gte=0"`
	IsActive *bool   `json:"is_active"`
}
