package matching

import (
	"fmt"

	"github.com/vvkostenko/mini-exchange/internal/domain"
)

// ToDo: DRY
type OrderBook struct {
	bids       map[int64][]*bookOrder
	asks       map[int64][]*bookOrder
	ordersById map[domain.OrderID]*bookOrder
}

func NewOrderBook() *OrderBook {
	return &OrderBook{
		bids:       make(map[int64][]*bookOrder),
		asks:       make(map[int64][]*bookOrder),
		ordersById: make(map[domain.OrderID]*bookOrder),
	}
}

func (b *OrderBook) Add(
	order *bookOrder) error {
	if order == nil {
		return fmt.Errorf("order cannot be nil")
	}

	if order.order.Id == domain.NilOrderID() {
		return fmt.Errorf("order Id cannot be empty")
	}

	if _, exists := b.ordersById[order.order.Id]; exists {
		return fmt.Errorf("order with Id %s already exists", order.order.Id)
	}

	if order.remainingQty <= 0 || order.remainingQty > order.order.Quantity {
		return fmt.Errorf("invalid remaining quantity")
	}

	price := order.order.PriceTicks
	levels := b.levelsFor(order.order.Side)
	if levels == nil {
		return fmt.Errorf("invalid order side")
	}
	levels[price] = append(levels[price], order)
	b.ordersById[order.order.Id] = order

	return nil
}

func (b *OrderBook) BestBid() *bookOrder {
	var best *bookOrder = nil

	for price, orders := range b.bids {
		if len(orders) == 0 {
			continue
		}

		if best == nil || price > best.order.PriceTicks {
			best = orders[0]
		}
	}

	return best
}

func (b *OrderBook) BestAsk() *bookOrder {
	var best *bookOrder = nil

	for price, orders := range b.asks {
		if len(orders) == 0 {
			continue
		}

		if best == nil || price < best.order.PriceTicks {
			best = orders[0]
		}
	}

	return best
}

func (b *OrderBook) Remove(orderId domain.OrderID) bool {
	order, exists := b.ordersById[orderId]
	if !exists {
		return false
	}

	price := order.order.PriceTicks

	levels := b.levelsFor(order.order.Side)
	orders := levels[price]

	for i, current := range orders {
		if current != order {
			continue
		}

		copy(orders[i:], orders[i+1:])
		orders[len(orders)-1] = nil
		orders = orders[:len(orders)-1]
		if len(orders) == 0 {
			delete(levels, price)
		} else {
			levels[price] = orders
		}

		delete(b.ordersById, orderId)
		return true
	}

	return false
}

func (b *OrderBook) levelsFor(
	side domain.Side) map[int64][]*bookOrder {
	switch side {
	case domain.Buy:
		return b.bids
	case domain.Sell:
		return b.asks
	default:
		return nil
	}
}
