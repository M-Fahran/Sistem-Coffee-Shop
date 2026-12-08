package internal

type CreateRequest struct {
	CategoryID int64   `json:"category_id" binding:"required,gt=0"`
	Name       string  `json:"name"        binding:"required,min=1,max=150"`
	Price      int64   `json:"price"       binding:"gte=0"`
	Stock      int     `json:"stock"       binding:"gte=0"`
	AddonID    []int64 `json:"addon_id"    binding:"omitempty,dive,gt=0"`
}

type UpdateRequest struct {
	CategoryID *int64  `json:"category_id" binding:"omitempty,gt=0"`
	Name       *string `json:"name"        binding:"omitempty,min=1,max=150"`
	Price      *int64  `json:"price"       binding:"omitempty,gte=0"`
	Stock      *int    `json:"stock"       binding:"omitempty,gte=0"`
	IsActive   *bool   `json:"is_active"`
	AddonID    []int64 `json:"addon_id"    binding:"omitempty,dive,gt=0"`
}
