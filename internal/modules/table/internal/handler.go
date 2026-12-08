package internal

import (
	"github.com/gin-gonic/gin"

	"coffeeshop/internal/support/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// publicTableView adalah bentuk meja yang boleh dilihat pelanggan. QR token
// sengaja tidak ikut: pelanggan sudah memegangnya, dan membocorkannya lagi di
// respons hanya menambah jalan untuk memakainya di meja lain.
type publicTableView struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
}

// CreateSession POST /qr/:token/session
func (h *Handler) CreateSession(c *gin.Context) {
	token, err := bindQRTokenParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	sess, err := h.svc.CreateSession(c.Request.Context(), token)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "session created", gin.H{
		"session_token": sess.Token,
		"expires_at":    sess.ExpiresAt,
		"table":         publicTableView{ID: sess.Table.ID, Number: sess.Table.Number},
	})
}

// EndSessions POST /tables/:id/end-sessions
func (h *Handler) EndSessions(c *gin.Context) {
	id, err := bindIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	if err := h.svc.EndSessions(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	response.OK(c, "table sessions ended", nil)
}

// List GET /tables
func (h *Handler) List(c *gin.Context) {
	req, err := bindListTableRequest(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	result, err := h.svc.List(c.Request.Context(), req.toInput())
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.Paginated(c, "tables", result.Items, response.PageMeta{
		Page:    result.Page,
		PerPage: result.PerPage,
		Total:   result.Total,
	})
}

// GetByID GET /tables/:id
func (h *Handler) GetByID(c *gin.Context) {
	id, err := bindIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	t, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.OK(c, "table detail", t)
}

// Create POST /tables
func (h *Handler) Create(c *gin.Context) {
	req, err := bindCreateTableRequest(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	t, err := h.svc.Create(c.Request.Context(), req.toInput())
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.Created(c, "table created", t)
}

// Update PATCH /tables/:id
func (h *Handler) Update(c *gin.Context) {
	id, err := bindIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	req, err := bindUpdateTableRequest(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	t, err := h.svc.Update(c.Request.Context(), id, req.toInput())
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.OK(c, "table updated", t)
}

// Delete DELETE /tables/:id
func (h *Handler) Delete(c *gin.Context) {
	id, err := bindIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	response.NoContent(c)
}

// RotateQR POST /tables/:id/rotate-qr
func (h *Handler) RotateQR(c *gin.Context) {
	id, err := bindIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	t, err := h.svc.RotateQRToken(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.OK(c, "qr token rotated", t)
}
