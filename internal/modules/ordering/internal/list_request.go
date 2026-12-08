package internal

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"coffeeshop/internal/config"
	"coffeeshop/internal/support/exception"
)

const (
	defaultOrdersPerPage = 20
	maxOrdersPerPage     = 100
	dateLayout           = "2006-01-02"
)

// ListOrdersFilter is the validated query for the order list.
type ListOrdersFilter struct {
	Status  *config.OrderStatus
	TableID *int64
	From    *time.Time // inclusive, parsed date 00:00
	To      *time.Time // exclusive, parsed date + 1 day
	Page    int
	PerPage int
}

type listOrdersRequest struct {
	Status  string `form:"status"`
	TableID *int64 `form:"table_id" binding:"omitempty,gt=0"`
	From    string `form:"from"`
	To      string `form:"to"`
	Page    int    `form:"page"    binding:"omitempty,min=1"`
	PerPage int    `form:"per_page" binding:"omitempty,min=1,max=100"`
}

func bindListOrdersRequest(c *gin.Context) (*listOrdersRequest, error) {
	var req listOrdersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		return nil, exception.Validation(err)
	}
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PerPage == 0 {
		req.PerPage = defaultOrdersPerPage
	}
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))
	return &req, nil
}

func (r *listOrdersRequest) toFilter() (ListOrdersFilter, error) {
	f := ListOrdersFilter{
		TableID: r.TableID,
		Page:    r.Page,
		PerPage: r.PerPage,
	}

	if r.Status != "" {
		s, err := config.ParseOrderStatus(r.Status)
		if err != nil {
			return f, exception.BadRequest("ORDER_400", "unknown order status")
		}
		f.Status = &s
	}

	if r.From != "" {
		t, err := time.Parse(dateLayout, r.From)
		if err != nil {
			return f, exception.BadRequest("ORDER_400", "invalid from date, use YYYY-MM-DD")
		}
		f.From = &t
	}

	if r.To != "" {
		t, err := time.Parse(dateLayout, r.To)
		if err != nil {
			return f, exception.BadRequest("ORDER_400", "invalid to date, use YYYY-MM-DD")
		}
		end := t.AddDate(0, 0, 1) // date range is inclusive of "to"
		f.To = &end
	}

	return f, nil
}
