package internal

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/identity"
	"coffeeshop/internal/modules/table"
	"coffeeshop/internal/support/exception"
	"coffeeshop/internal/support/response"
)

// idempotencyHeader — klien mengirim UUID yang sama saat mencoba ulang
// request yang gagal karena jaringan.
const idempotencyHeader = "Idempotency-Key"

// maxIdempotencyKeyLength menjaga agar key tidak dipakai menitipkan data
// besar ke Redis.
const maxIdempotencyKeyLength = 128

type OrdersController struct {
	svc      *OrdersService
	payments *PaymentService
}

func NewOrdersController(svc *OrdersService, payments *PaymentService) *OrdersController {
	return &OrdersController{svc: svc, payments: payments}
}

// ============================================================================
// Pelanggan
// ============================================================================

// CreateCustomerOrder POST /api/v1/customer/orders
//
// table_id TIDAK dibaca dari body. Diambil dari session token hasil scan QR,
// sehingga pelanggan tidak bisa memesan atas nama meja lain.
func (h *OrdersController) CreateCustomerOrder(c *gin.Context) {
	ref, ok := table.CurrentTable(c)
	if !ok {
		_ = c.Error(exception.Unauthorized("SESSION_401", "table session required"))
		return
	}

	req, err := BindCreateOrderRequest(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	idemKey, err := idempotencyKey(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	in := req.ToServiceInput(nil, config.OrderSourceQR, nil)
	in.UserAgent = optionalString(c.Request.UserAgent())
	in.IPAddress = optionalString(c.ClientIP())

	order, err := h.svc.CreateCustomerOrder(c.Request.Context(), ref.ID, idemKey, in)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.Created(c, "order created successfully", order)
}

// GetCustomerOrder GET /api/v1/customer/orders/:id
//
// Hanya bisa membaca pesanan milik mejanya sendiri.
func (h *OrdersController) GetCustomerOrder(c *gin.Context) {
	ref, ok := table.CurrentTable(c)
	if !ok {
		_ = c.Error(exception.Unauthorized("SESSION_401", "table session required"))
		return
	}

	orderID, err := orderIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	order, err := h.svc.GetTableOrder(c.Request.Context(), orderID, ref.ID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "order retrieved successfully", order)
}

// ============================================================================
// Kasir
// ============================================================================

// CreateCashierOrder POST /api/v1/orders
func (h *OrdersController) CreateCashierOrder(c *gin.Context) {
	userID, ok := identity.UserID(c)
	if !ok {
		_ = c.Error(exception.Unauthorized("AUTH_401", "authentication required"))
		return
	}

	req, err := BindCashierOrderRequest(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	idemKey, err := idempotencyKey(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	in := req.ToServiceInput(req.TableID, config.OrderSourceCashier, &userID)
	in.UserAgent = optionalString(c.Request.UserAgent())
	in.IPAddress = optionalString(c.ClientIP())

	order, err := h.svc.CreateCashierOrder(c.Request.Context(), userID, req.TableID, idemKey, in)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.Created(c, "order created successfully", order)
}

// GetAllOrders GET /api/v1/orders?status=&table_id=&from=&to=&page=&per_page=
func (h *OrdersController) GetAllOrders(c *gin.Context) {
	req, err := bindListOrdersRequest(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	filter, err := req.toFilter()
	if err != nil {
		_ = c.Error(err)
		return
	}

	orders, total, err := h.svc.GetAllOrders(c.Request.Context(), filter)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.Paginated(c, "orders retrieved successfully", orders, response.PageMeta{
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Total:   total,
	})
}

// GetOrderDetail GET /api/v1/orders/:id
func (h *OrdersController) GetOrderDetail(c *gin.Context) {
	orderID, err := orderIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	order, err := h.svc.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.OK(c, "order retrieved successfully", order)
}

// ============================================================================
// Payment instruction (online charge)
// ============================================================================

// ChargeCustomerOrder POST /api/v1/customer/orders/:id/charge
//
// Creates (or returns) the gateway instruction for an online order. Ownership
// is enforced: the order must belong to the caller's table session.
func (h *OrdersController) ChargeCustomerOrder(c *gin.Context) {
	ref, ok := table.CurrentTable(c)
	if !ok {
		_ = c.Error(exception.Unauthorized("SESSION_401", "table session required"))
		return
	}

	orderID, err := orderIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	order, err := h.svc.GetTableOrder(c.Request.Context(), orderID, ref.ID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.charge(c, &order)
}

// ChargeOrder POST /api/v1/orders/:id/charge — staff retry for an order.
func (h *OrdersController) ChargeOrder(c *gin.Context) {
	orderID, err := orderIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	order, err := h.svc.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	h.charge(c, &order)
}

func (h *OrdersController) charge(c *gin.Context, order *Order) {
	instruction, err := h.payments.Charge(c.Request.Context(), order, "")
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.OK(c, "payment instruction", instruction)
}

// updateStatusRequest menerima status sebagai string ("preparing"), bukan
// angka. Kontrak API tetap terbaca meski di database SMALLINT.
type updateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// UpdateStatus PATCH /api/v1/orders/:id/status
func (h *OrdersController) UpdateStatus(c *gin.Context) {
	userID, ok := identity.UserID(c)
	if !ok {
		_ = c.Error(exception.Unauthorized("AUTH_401", "authentication required"))
		return
	}

	orderID, err := orderIDParam(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	var req updateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(exception.Validation(err))
		return
	}

	next, err := config.ParseOrderStatus(req.Status)
	if err != nil {
		_ = c.Error(exception.BadRequest("ORDER_400", "unknown order status"))
		return
	}

	order, err := h.svc.UpdateStatus(c.Request.Context(), orderID, next, userID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.OK(c, "order status updated", order)
}

// ============================================================================
// Helper
// ============================================================================

func orderIDParam(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, exception.BadRequest("ORDER_400", "invalid order id")
	}
	return id, nil
}

func idempotencyKey(c *gin.Context) (string, error) {
	key := c.GetHeader(idempotencyHeader)
	if len(key) > maxIdempotencyKeyLength {
		return "", exception.BadRequest("ORDER_400", "idempotency key is too long")
	}
	return key, nil
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
