package internal

// LoginRequest adalah body POST /api/v1/auth/login.
//
// batas max=72 pada password mengikuti batas bcrypt; lebih panjang dari itu
// diam-diam terpotong dan kredensial tidak akan pernah cocok lagi.
type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email,max=100"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}
