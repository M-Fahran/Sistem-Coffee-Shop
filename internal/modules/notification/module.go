// Package notification menjalankan worker outbox: mengirim email invoice dan
// notifikasi pesanan siap. Ia membaca pesanan lewat ordering.ReadAPI dan nomor
// meja lewat table.Reader — tidak pernah menyentuh tabel modul lain langsung.
package notification

import (
	"context"
	"log/slog"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/notification/internal"
	"coffeeshop/internal/modules/ordering"
	"coffeeshop/internal/modules/table"
	"coffeeshop/internal/support/mailer"
)

type Module struct {
	worker *internal.OutboxWorker
}

func NewModule(
	pool *config.Pool,
	orders ordering.ReadAPI,
	tables table.Reader,
	mail mailer.Mailer,
	log *slog.Logger,
	shopName string,
) *Module {
	outbox := internal.NewOutboxRepository(pool)
	return &Module{
		worker: internal.NewOutboxWorker(outbox, orders, tables, mail, log, shopName),
	}
}

// Start menjalankan worker di goroutine sampai ctx dibatalkan.
func (m *Module) Start(ctx context.Context) {
	go m.worker.Run(ctx)
}
