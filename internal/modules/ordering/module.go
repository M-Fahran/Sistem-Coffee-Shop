// Package ordering memiliki pesanan dan siklus pembayarannya.
//
// Orders dan payment sengaja satu modul: status pesanan dan status pembayaran
// berubah dalam transaksi yang SAMA (lihat payment_repository.go). Memisahnya
// jadi dua modul akan memaksa transaksi melintasi batas modul, dan atomisitas
// itu lebih penting daripada kerapian struktur.
package ordering

import (
	"log/slog"

	"coffeeshop/internal/config"
	"coffeeshop/internal/middleware"
	"coffeeshop/internal/modules/ordering/internal"
	"coffeeshop/internal/support/cache"
	"coffeeshop/internal/support/httpx"
	"coffeeshop/internal/support/payment"
)

type Module struct {
	orders  *internal.OrdersController
	payment *internal.PaymentController
	cfg     *config.Config
}

func NewModule(
	pool *config.Pool,
	rdb *config.RedisClient,
	cfg *config.Config,
	log *slog.Logger,
) *Module {
	gateway, fake := newGateway(cfg)

	ordersRepo := internal.NewOrdersRepository(pool)
	paymentRepo := internal.NewPaymentRepository(pool)
	idem := cache.NewIdempotencyStore(rdb)

	ordersSvc := internal.NewOrdersService(ordersRepo, idem, log, gateway.Name())
	paymentSvc := internal.NewPaymentService(paymentRepo, ordersRepo, gateway, log)

	return &Module{
		orders:  internal.NewOrdersController(ordersSvc, paymentSvc),
		payment: internal.NewPaymentController(paymentSvc, fake),
		cfg:     cfg,
	}
}

// newGateway memilih gateway dari konfigurasi. FakeGateway dikembalikan juga
// (hanya saat dipakai) supaya simulator dev bisa menandatangani notifikasi
// dengan mekanisme yang sama seperti verifikasinya.
func newGateway(cfg *config.Config) (payment.Gateway, *payment.FakeGateway) {
	if cfg.Payment.Provider == "fake" {
		f := payment.NewFakeGateway(cfg.Payment.FakeSecret)
		return f, f
	}
	return payment.NewMidtransGateway(cfg.Payment.ServerKey, cfg.Payment.IsProduction), nil
}

func (m *Module) RegisterRoutes(g httpx.RouteGroups, rdb *config.RedisClient) {
	// Pelanggan — table diambil dari session, bukan body.
	g.Customer.POST("/orders", middleware.RateLimitCreate(rdb), m.orders.CreateCustomerOrder)
	g.Customer.GET("/orders/:id", middleware.RateLimitGet(rdb), m.orders.GetCustomerOrder)
	g.Customer.POST("/orders/:id/charge", middleware.RateLimitCreate(rdb), m.orders.ChargeCustomerOrder)

	// Kasir.
	g.Staff.POST("/orders", middleware.RateLimitCreate(rdb), m.orders.CreateCashierOrder)
	g.Staff.GET("/orders", middleware.RateLimitGet(rdb), m.orders.GetAllOrders)
	g.Staff.GET("/orders/:id", middleware.RateLimitGet(rdb), m.orders.GetOrderDetail)
	g.Staff.PATCH("/orders/:id/status", middleware.RateLimitUpdate(rdb), m.orders.UpdateStatus)
	g.Staff.POST("/orders/:id/charge", middleware.RateLimitCreate(rdb), m.orders.ChargeOrder)
	g.Staff.POST("/orders/:id/settle-cash", middleware.RateLimitUpdate(rdb), m.payment.SettleCash)

	// Webhook gateway — tanpa auth, keamanannya dari verifikasi signature.
	g.Public.POST("/payments/webhook", middleware.RateLimitPublic(rdb), m.payment.Webhook)

	// Simulator dev — jangan pernah hidup di production.
	if !m.cfg.IsProduction() {
		dev := g.Public.Group("/dev")
		dev.POST("/simulate-payment", m.payment.SimulatePayment)
	}
}
