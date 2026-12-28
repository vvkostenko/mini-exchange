package matching

import "github.com/vvkostenko/mini-exchange/internal/domain"

type bookOrder struct {
	order        domain.Order
	remainingQty int64
}

func newBookOrder(
	order domain.Order) *bookOrder {
	return &bookOrder{
		order:        order,
		remainingQty: order.Quantity,
	}
}
