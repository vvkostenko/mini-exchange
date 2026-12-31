package matching

import (
	"testing"

	"github.com/vvkostenko/mini-exchange/internal/domain"
)

func createTestOrder(
	side domain.Side,
	price int64,
	qty int64,
) *bookOrder {
	return newBookOrder(
		domain.Order{
			Id:         domain.NewOrderID(),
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
			t.Fatalf("failed to add new order: %v", err)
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
		t.Fatal("expected best bid, got nil")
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
	if book.BestAsk() != nil {
		t.Error("expected empty ask side")
	}
	if book.Remove(orders[0].order.Id) {
		t.Error("expected removal of a missing order to fail")
	}
}

func TestAddRejectsInvalidOrders(t *testing.T) {
	tests := []struct {
		name  string
		order *bookOrder
	}{
		{"nil order", nil},
		{"empty ID", newBookOrder(domain.Order{Side: domain.Buy, PriceTicks: 100, Quantity: 1})},
		{"invalid side", newBookOrder(domain.Order{Id: domain.NewOrderID(), Side: domain.Side(255), PriceTicks: 100, Quantity: 1})},
		{"zero remaining quantity", &bookOrder{order: domain.Order{Id: domain.NewOrderID(), Side: domain.Buy, PriceTicks: 100, Quantity: 1}}},
		{"remaining quantity above original", &bookOrder{
			order:        domain.Order{Id: domain.NewOrderID(), Side: domain.Buy, PriceTicks: 100, Quantity: 1},
			remainingQty: 2,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := NewOrderBook()
			if err := book.Add(tt.order); err == nil {
				t.Error("Add() error = nil, want invalid order error")
			}
		})
	}
}

func TestAddRejectsDuplicateID(t *testing.T) {
	book := NewOrderBook()
	order := createTestOrder(domain.Buy, 1000, 1)

	if err := book.Add(order); err != nil {
		t.Fatalf("first Add() returned unexpected error: %v", err)
	}
	if err := book.Add(order); err == nil {
		t.Error("duplicate Add() error = nil, want duplicate ID error")
	}
}

func TestEmptyBookHasNoBestPrices(t *testing.T) {
	book := NewOrderBook()

	if book.BestBid() != nil {
		t.Error("empty bid side returned a best bid")
	}
	if book.BestAsk() != nil {
		t.Error("empty ask side returned a best ask")
	}
}
