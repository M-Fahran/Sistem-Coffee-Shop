package internal

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"coffeeshop/internal/support/exception"
)

// ============================================================================
// Path param
// ============================================================================

// bindIDParam membaca :id dari path.
func bindIDParam(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, exception.BadRequest("TABLE_400", "invalid table id")
	}
	return id, nil
}

// bindQRTokenParam membaca :token dari path.
// QR token selalu tepat 64 karakter hex (32 byte).
func bindQRTokenParam(c *gin.Context) (string, error) {
	token := strings.TrimSpace(c.Param("token"))
	if len(token) != 64 || !isHex(token) {
		return "", exception.NotFound("TABLE_404", "invalid QR token")
	}
	return token, nil
}

func isHex(s string) bool {
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
		case c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// ============================================================================
// Create
// ============================================================================

type createTableRequest struct {
	Number   string `json:"number"    binding:"required,min=1,max=20"`
	IsActive *bool  `json:"is_active"` // nullable; default true if not provided
}

func bindCreateTableRequest(c *gin.Context) (*createTableRequest, error) {
	var req createTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, exception.Validation(err)
	}
	req.Number = strings.TrimSpace(req.Number)
	if err := validateTableNumber(req.Number); err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *createTableRequest) toInput() CreateTableInput {
	isActive := true // default
	if r.IsActive != nil {
		isActive = *r.IsActive
	}
	return CreateTableInput{Number: r.Number, IsActive: isActive}
}

// ============================================================================
// Update
// ============================================================================

type updateTableRequest struct {
	Number   string `json:"number"    binding:"required,min=1,max=20"`
	IsActive *bool  `json:"is_active"` // nullable; default true if not provided
}

func bindUpdateTableRequest(c *gin.Context) (*updateTableRequest, error) {
	var req updateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return nil, exception.Validation(err)
	}
	req.Number = strings.TrimSpace(req.Number)
	if err := validateTableNumber(req.Number); err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *updateTableRequest) toInput() UpdateTableInput {
	isActive := true
	if r.IsActive != nil {
		isActive = *r.IsActive
	}
	return UpdateTableInput{Number: r.Number, IsActive: isActive}
}

func validateTableNumber(number string) error {
	if strings.ContainsAny(number, " \t\n") {
		return exception.BadRequest("TABLE_400", "table number must not contain whitespace")
	}
	return nil
}

// ============================================================================
// List
// ============================================================================

const tablesPerPage = 10

type listTableRequest struct {
	Search   string `form:"search" binding:"omitempty"`
	IsActive *bool  `form:"is_active"`
	Page     int    `form:"page" binding:"omitempty,min=1"`
}

func bindListTableRequest(c *gin.Context) (*listTableRequest, error) {
	var req listTableRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, exception.Validation(err)
	}
	if req.Page == 0 {
		req.Page = 1
	}
	req.Search = strings.TrimSpace(req.Search)
	return &req, nil
}

func (r *listTableRequest) toInput() ListTablesInput {
	return ListTablesInput{
		Search:   r.Search,
		IsActive: r.IsActive,
		Page:     r.Page,
		PerPage:  tablesPerPage, // dikunci 10, klien tidak bisa menimpa
	}
}
