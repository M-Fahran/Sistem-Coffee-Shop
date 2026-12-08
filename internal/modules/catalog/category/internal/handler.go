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
	categories, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		_ = c.Error(exception.Internal(err))
		return
	}
	response.OK(c, "Berhasil mengambil kategori", categories)
}

func (h *Handler) Create(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(exception.Validation(err))
		return
	}

	categories, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(exception.Internal(err))
		return
	}
	response.Created(c, "Berhasil menambahkan kategori", categories)
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(exception.Validation(err))
		return
	}

	if err := h.service.Update(c.Request.Context(), id, req); err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			_ = c.Error(exception.NotFound("CATEGORY_404", "kategori tidak ditemukan"))
			return
		}
		_ = c.Error(exception.Internal(err))
		return
	}
	response.OK(c, "Berhasil memperbarui data kategori", nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, ErrCategoryNotFound) {
			_ = c.Error(exception.NotFound("CATEGORY_404", "kategori tidak ditemukan"))
			return
		}

		if isForeignKeyViolation(err) {
			_ = c.Error(exception.Conflict("CATEGORY_409",
				"kategori ini tidak bisa dihapus karena masih ada produk yang termasuk kategori ini"))
			return
		}

		_ = c.Error(exception.Internal(err))
		return
	}
	response.OK(c, "Berhasil menghapus kategori", nil)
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
