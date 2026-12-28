package matching

import (
	"testing"
	"uuid"

	"github.com/vvkostenko/mini-exchange/internal/domain"
)

func createTestOrder(
	side domain.Side,
	price int64,
	qty int64,
) *bookOrder {
	return newBookOrder(
		domain.Order{
			Id:         uuid.New(),
			Side:       side,
			PriceTicks: price,
			Quantity:   qty,
		})
}

func setupOrderBook(
	t *testing.T,
	orders []*bookOrder) *OrderBook {
	t.Helper()

	book := NewOrderBook()

	for _, order := range orders {
		if err := book.Add(order); err != nil {
			t.Fatalf("failed to ad new order: %v", err)
		}
	}

	return book
}

func TestBestBid(t *testing.T) {
	orders := []*bookOrder{
		createTestOrder(domain.Buy, 10000, 5),
		createTestOrder(domain.Buy, 15000, 10),
		createTestOrder(domain.Buy, 5000, 15),
	}

	book := setupOrderBook(t, orders)

	best := book.BestBid()

	if best == nil {
		t.Fatal("expected best bit, got nil")
	}

	if best.order.PriceTicks != 15000 {
		t.Errorf(
			"expected price 15000, got %d",
			best.order.PriceTicks,
		)
	}
}

func TestBestAsk(t *testing.T) {
	orders := []*bookOrder{
		createTestOrder(domain.Sell, 10000, 5),
		createTestOrder(domain.Sell, 15000, 10),
		createTestOrder(domain.Sell, 5000, 15),
	}

	book := setupOrderBook(t, orders)

	best := book.BestAsk()

	if best == nil {
		t.Fatal("expected best ask, got nil")
	}

	if best.order.PriceTicks != 5000 {
		t.Errorf(
			"expected price 5000, got %d",
			best.order.PriceTicks,
		)
	}
}

func TestFifo(t *testing.T) {
	order1 := createTestOrder(domain.Buy, 1000, 1)
	order2 := createTestOrder(domain.Buy, 1000, 1)

	book := setupOrderBook(t, []*bookOrder{order1, order2})

	best := book.BestBid()

	if best.order.Id != order1.order.Id {
		t.Error("expected first order to have priority")
	}
}

func TestRemove(t *testing.T) {
	orders := []*bookOrder{
		createTestOrder(domain.Sell, 1000, 1),
		createTestOrder(domain.Sell, 1000, 1),
	}

	book := setupOrderBook(t, orders)

	for _, order := range orders {
		if !book.Remove(order.order.Id) {
			t.Fatal("expected order to be removed")
		}
	}
}
