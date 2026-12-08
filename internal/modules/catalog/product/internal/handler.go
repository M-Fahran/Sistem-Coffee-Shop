package internal

import (
	"errors"
	"strconv"

	"coffeeshop/internal/config"
	"coffeeshop/internal/support/exception"
	"coffeeshop/internal/support/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(c *gin.Context) {
	categoryID := c.Query("category_id")
	filterStatus := "true"
	role, exists := c.Get("role")

	if exists && role == "admin" {
		statusQuery := c.Query("is_active")
		if statusQuery != "" {
			filterStatus = statusQuery
		} else {
			// Admin default: tampilkan semua (aktif + nonaktif).
			filterStatus = ""
		}
	}

	products, err := h.service.GetAll(c.Request.Context(), filterStatus, categoryID)
	if err != nil {
		_ = c.Error(exception.Internal(err))
		return
	}
	response.OK(c, "Berhasil mengambil produk", products)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(exception.Validation(err))
		return
	}

	newID, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(exception.Internal(err))
		return
	}
	response.Created(c, "Berhasil menambahkan produk", newID)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(exception.Validation(err))
		return
	}

	if err := h.service.Update(c.Request.Context(), id, req); err != nil {
		if errors.Is(err, ErrProductNotFound) {
			_ = c.Error(exception.NotFound("PRODUCT_404", "Produk tidak ditemukan"))
			return
		}
		_ = c.Error(exception.Internal(err))
		return
	}
	response.OK(c, "Berhasil memperbarui data produk", nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrProductNotFound) {
			_ = c.Error(exception.NotFound("PRODUCT_404", "Produk tidak ditemukan"))
			return
		}

		if isForeignKeyViolation(err) {
			_ = c.Error(exception.Conflict("PRODUCT_409",
				"Menu ini tidak bisa dihapus karena sudah memiliki riwayat pesanan. "+
					"Silakan gunakan fitur Update untuk menonaktifkan (is_active = false) menu ini."))
			return
		}

		_ = c.Error(exception.Internal(err))
		return
	}
	response.OK(c, "Berhasil menghapus produk secara permanen", nil)
}

// ============================================================================
// Helpers
// ============================================================================

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		_ = c.Error(exception.BadRequest("REQUEST_400", "Format ID tidak valid"))
		return 0, false
	}
	return id, true
}

func isForeignKeyViolation(err error) bool {
	var pgErr *config.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == config.PgErrForeignKeyViolation
	}
	return false
}
