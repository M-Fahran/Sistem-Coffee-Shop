// Package ordering exposes a narrow read surface for other modules. The write
// path (create order, status, payment) stays inside the module.
package ordering

import (
	"context"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/ordering/internal"
)

// Public projections — aliases so callers do not import internal/.
type (
	Order          = internal.Order
	OrderItem      = internal.OrderItem
	OrderItemAddon = internal.OrderItemAddon
)

// ReadAPI is what the notification module needs to build an invoice.
type ReadAPI interface {
	GetOrderWithItems(ctx context.Context, orderID int64) (Order, error)
}

type readAPI struct {
	repo *internal.OrdersRepository
}

// NewReadAPI builds a read-only accessor. It owns no cache and no tokens, so
// it can be wired independently of the full module.
func NewReadAPI(pool *config.Pool) ReadAPI {
	return &readAPI{repo: internal.NewOrdersRepository(pool)}
}

func (r *readAPI) GetOrderWithItems(ctx context.Context, orderID int64) (Order, error) {
	order, err := r.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return Order{}, err
	}
	items, err := r.repo.GetItemsByOrderID(ctx, orderID)
	if err != nil {
		return Order{}, err
	}
	order.Items = items
	return order, nil
}
