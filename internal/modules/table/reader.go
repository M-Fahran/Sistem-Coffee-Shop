package table

import (
	"context"

	"coffeeshop/internal/config"
	"coffeeshop/internal/modules/table/internal"
)

// Reader is the read-only surface other modules use to resolve a table number.
type Reader interface {
	TableNumber(ctx context.Context, id int64) (string, error)
}

type reader struct {
	repo *internal.Repository
}

func NewReader(pool *config.Pool) Reader {
	return &reader{repo: internal.NewRepository(pool)}
}

func (r *reader) TableNumber(ctx context.Context, id int64) (string, error) {
	t, err := r.repo.FindByID(ctx, id)
	if err != nil {
		return "", err
	}
	return t.Number, nil
}
