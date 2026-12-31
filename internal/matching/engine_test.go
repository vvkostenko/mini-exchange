package matching_test

import (
	"testing"

	"github.com/vvkostenko/mini-exchange/internal/domain"
	"github.com/vvkostenko/mini-exchange/internal/matching"
)

type expectedTrade struct {
	makerID  domain.OrderID
	takerID  domain.OrderID
	price    int64
	quantity int64
}

func submitOrder(
	t *testing.T,
	engine *matching.Engine,
	order domain.Order,
) matching.SubmitResult {
	t.Helper()

	result, err := engine.Submit(order)
	if err != nil {
		t.Fatalf("Submit() returned unexpected error: %v",
			err)
	}
	return result
}

func requireTrades(t *testing.T,
	result matching.SubmitResult,
	want ...expectedTrade) {
	t.Helper()

	if len(result.Trades) != len(want) {
		t.Fatalf("Trades count = %d, want %d",
			len(result.Trades), len(want))
	}
	for i, expected := range want {
		actual := result.Trades[i]
		if actual.MakerOrderId != expected.makerID {
			t.Errorf("trade[%d] maker = %v, want %v",
				i, actual.MakerOrderId, expected.makerID)
		}
		if actual.TakerOrderId != expected.takerID {
			t.Errorf("trade[%d] taker = %v, want %v",
				i, actual.TakerOrderId, expected.takerID)
		}
		if actual.PriceTicks != expected.price {
			t.Errorf("trade[%d] price = %d, want %d",
				i, actual.PriceTicks, expected.price)
		}
		if actual.Quantity != expected.quantity {
			t.Errorf("trade[%d] quantity = %d, want %d",
				i, actual.Quantity, expected.quantity)
		}
	}
}

func TestNonCrossingOrdersRestAndMatchLater(t *testing.T) {
	engine := matching.NewEngine()
	instrumentID := domain.InstrumentId("test")

	buy := domain.NewOrder(
		instrumentID, domain.Buy, 500, 4)

	sell := domain.NewOrder(
		instrumentID, domain.Sell, 600, 6)

	buyResult := submitOrder(t, engine, buy)
	sellResult := submitOrder(t, engine, sell)
	requireTrades(t, buyResult)
	requireTrades(t, sellResult)
	if buyResult.RemainingQty != 4 || sellResult.RemainingQty != 6 {
		t.Fatalf("remaining quantities = (%d, %d), want (4, 6)",
			buyResult.RemainingQty, sellResult.RemainingQty)
	}

	crossingBuy := domain.NewOrder(instrumentID, domain.Buy, 600, 2)
	buyResult = submitOrder(t, engine, crossingBuy)
	requireTrades(t, buyResult, expectedTrade{
		makerID:  sell.Id,
		takerID:  crossingBuy.Id,
		price:    600,
		quantity: 2,
	})

	crossingSell := domain.NewOrder(
		instrumentID, domain.Sell, 500, 4)

	sellResult = submitOrder(t, engine, crossingSell)

	requireTrades(t, sellResult, expectedTrade{
		makerID:  buy.Id,
		takerID:  crossingSell.Id,
		price:    500,
		quantity: 4,
	})
}

func TestFullMatchUsesMakerPrice(t *testing.T) {
	engine := matching.NewEngine()
	instrumentID := domain.InstrumentId("test")

	sell := domain.NewOrder(
		instrumentID, domain.Sell, 500, 10)

	submitOrder(t, engine, sell)

	buy := domain.NewOrder(
		instrumentID, domain.Buy, 600, 10)

	result := submitOrder(t, engine, buy)

	requireTrades(t, result, expectedTrade{
		makerID:  sell.Id,
		takerID:  buy.Id,
		price:    sell.PriceTicks,
		quantity: 10,
	})

	if result.RemainingQty != 0 {
		t.Errorf("remaining taker quantity = %d, want 0",
			result.RemainingQty)
	}
}

func TestPartialMakerFillPreservesFIFO(t *testing.T) {
	engine := matching.NewEngine()
	instrumentID := domain.InstrumentId("test")

	first := domain.NewOrder(
		instrumentID, domain.Sell, 500, 3)

	second := domain.NewOrder(
		instrumentID, domain.Sell, 500, 1)

	submitOrder(t, engine, first)
	submitOrder(t, engine, second)

	firstBuy := domain.NewOrder(
		instrumentID, domain.Buy, 500, 2)

	firstResult := submitOrder(t, engine, firstBuy)

	requireTrades(t, firstResult, expectedTrade{
		makerID: first.Id, takerID: firstBuy.Id, price: 500, quantity: 2,
	})

	if firstResult.RemainingQty != 0 {
		t.Errorf("remaining first taker quantity = %d, want 0",
			firstResult.RemainingQty)
	}

	secondBuy := domain.NewOrder(
		instrumentID, domain.Buy, 500, 2)

	secondResult := submitOrder(t, engine, secondBuy)

	requireTrades(t, secondResult,
		expectedTrade{
			makerID:  first.Id,
			takerID:  secondBuy.Id,
			price:    500,
			quantity: 1},

		expectedTrade{
			makerID:  second.Id,
			takerID:  secondBuy.Id,
			price:    500,
			quantity: 1},
	)
	if secondResult.RemainingQty != 0 {
		t.Errorf("remaining second taker quantity = %d, want 0",
			secondResult.RemainingQty)
	}
}

func TestPricePriorityAndRestingTakerRemainder(t *testing.T) {
	t.Run("buy takes lowest asks", func(t *testing.T) {
		engine := matching.NewEngine()
		instrumentID := domain.InstrumentId("test")

		expensive := domain.NewOrder(
			instrumentID, domain.Sell, 600, 2)

		cheap := domain.NewOrder(
			instrumentID, domain.Sell, 500, 2)

		submitOrder(t, engine, expensive)
		submitOrder(t, engine, cheap)

		buy := domain.NewOrder(instrumentID, domain.Buy, 600, 5)
		result := submitOrder(t, engine, buy)

		requireTrades(t, result,
			expectedTrade{
				makerID:  cheap.Id,
				takerID:  buy.Id,
				price:    500,
				quantity: 2},

			expectedTrade{
				makerID:  expensive.Id,
				takerID:  buy.Id,
				price:    600,
				quantity: 2},
		)
		if result.RemainingQty != 1 {
			t.Fatalf("remaining buy quantity = %d, want 1",
				result.RemainingQty)
		}

		sell := domain.NewOrder(
			instrumentID, domain.Sell, 600, 1)

		sellResult := submitOrder(t, engine, sell)

		requireTrades(t, sellResult,
			expectedTrade{
				makerID:  buy.Id,
				takerID:  sell.Id,
				price:    600,
				quantity: 1,
			})
	})

	t.Run("sell takes highest bids", func(t *testing.T) {
		engine := matching.NewEngine()
		instrumentID := domain.InstrumentId("test")

		low := domain.NewOrder(
			instrumentID, domain.Buy, 500, 2)

		high := domain.NewOrder(
			instrumentID, domain.Buy, 600, 2)

		submitOrder(t, engine, low)
		submitOrder(t, engine, high)

		sell := domain.NewOrder(
			instrumentID, domain.Sell, 500, 5)

		result := submitOrder(t, engine, sell)

		requireTrades(t, result,
			expectedTrade{
				makerID:  high.Id,
				takerID:  sell.Id,
				price:    600,
				quantity: 2},

			expectedTrade{
				makerID:  low.Id,
				takerID:  sell.Id,
				price:    500,
				quantity: 2},
		)
		if result.RemainingQty != 1 {
			t.Fatalf("remaining sell quantity = %d, want 1",
				result.RemainingQty)
		}

		buy := domain.NewOrder(
			instrumentID, domain.Buy, 500, 1)

		buyResult := submitOrder(t, engine, buy)

		requireTrades(t, buyResult,
			expectedTrade{
				makerID:  sell.Id,
				takerID:  buy.Id,
				price:    500,
				quantity: 1,
			})
	})
}

func TestInstrumentsHaveSeparateBooks(t *testing.T) {
	engine := matching.NewEngine()

	sellA := domain.NewOrder(
		"instrument-a", domain.Sell, 500, 5)

	buyB := domain.NewOrder(
		"instrument-b", domain.Buy, 500, 5)

	sellResult := submitOrder(t, engine, sellA)
	buyResult := submitOrder(t, engine, buyB)
	requireTrades(t, sellResult)
	requireTrades(t, buyResult)

	buyA := domain.NewOrder(
		"instrument-a", domain.Buy, 500, 5)
	buyAResult := submitOrder(t, engine, buyA)

	requireTrades(t, buyAResult, expectedTrade{
		makerID: sellA.Id, takerID: buyA.Id, price: 500, quantity: 5,
	})

	sellB := domain.NewOrder(
		"instrument-b", domain.Sell, 500, 5)
	sellBResult := submitOrder(t, engine, sellB)

	requireTrades(t, sellBResult,
		expectedTrade{
			makerID:  buyB.Id,
			takerID:  sellB.Id,
			price:    500,
			quantity: 5,
		})
}

func TestInvalidOrders(t *testing.T) {
	tests := []struct {
		name  string
		order domain.Order
	}{
		{
			name: "empty ID",
			order: domain.Order{
				InstrumentId: "test",
				Side:         domain.Buy,
				PriceTicks:   500,
				Quantity:     1,
			},
		},
		{
			name: "invalid side",
			order: domain.Order{
				Id:           domain.NewOrderID(),
				InstrumentId: "test",
				Side:         domain.Side(255),
				PriceTicks:   500,
				Quantity:     1,
			},
		},
		{"zero quantity",
			domain.NewOrder("test", domain.Buy, 500, 0)},

		{"negative quantity",
			domain.NewOrder("test", domain.Buy, 500, -1)},

		{"negative price",
			domain.NewOrder("test", domain.Buy, -1, 1)},

		{"empty instrument",
			domain.NewOrder("", domain.Buy, 500, 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := matching.NewEngine()
			result, err := engine.Submit(tt.order)

			if err != matching.ErrInvalidOrder {
				t.Errorf("Submit() error = %v, want %v",
					err, matching.ErrInvalidOrder)
			}
			if len(result.Trades) != 0 || result.RemainingQty != 0 {
				t.Errorf("Submit() result = %+v, want empty result",
					result)
			}
		})
	}
}

func TestDuplicateActiveOrderIDIsRejectedBeforeMatching(t *testing.T) {
	engine := matching.NewEngine()
	instrumentID := domain.InstrumentId("test")

	maker := domain.NewOrder(
		instrumentID, domain.Sell, 500, 2)
	submitOrder(t, engine, maker)

	duplicate := maker
	duplicate.Side = domain.Buy
	duplicate.Quantity = 1

	result, err := engine.Submit(duplicate)
	if err != matching.ErrDuplicateOrder {
		t.Fatalf("Submit() error = %v, want %v",
			err, matching.ErrDuplicateOrder)
	}
	if len(result.Trades) != 0 || result.RemainingQty != 0 {
		t.Errorf("Submit() result = %+v, want empty result",
			result)
	}

	validBuy := domain.NewOrder(
		instrumentID, domain.Buy, 500, 2)
	validResult := submitOrder(t, engine, validBuy)
	requireTrades(t, validResult, expectedTrade{
		makerID:  maker.Id,
		takerID:  validBuy.Id,
		price:    500,
		quantity: 2,
	})
}

func TestDuplicateActiveOrderIDIsRejectedAcrossInstruments(t *testing.T) {
	engine := matching.NewEngine()

	maker := domain.NewOrder(
		"instrument-a", domain.Sell, 500, 1)
	submitOrder(t, engine, maker)

	duplicate := maker
	duplicate.InstrumentId = "instrument-b"
	duplicate.Side = domain.Buy
	result, err := engine.Submit(duplicate)

	if err != matching.ErrDuplicateOrder {
		t.Fatalf("Submit() error = %v, want %v",
			err, matching.ErrDuplicateOrder)
	}
	if len(result.Trades) != 0 || result.RemainingQty != 0 {
		t.Errorf("Submit() result = %+v, want empty result",
			result)
	}
}

func TestCancelExistingOrder(t *testing.T) {
	engine := matching.NewEngine()

	instrumentID := domain.InstrumentId("test")

	buy := domain.NewOrder(
		instrumentID, domain.Buy, 1000, 10)

	sell := domain.NewOrder(
		instrumentID, domain.Sell, 1000, 10)

	submitOrder(t, engine, buy)
	err := engine.Cancel(instrumentID, buy.Id)
	if err != nil {
		t.Errorf("Cancel() result = '%v', want '%v'",
			err, nil)
	}

	result := submitOrder(t, engine, sell)
	requireTrades(t, result)

	if result.RemainingQty != sell.Quantity {
		t.Errorf("remaining sell quantity %d, want %d",
			result.RemainingQty, sell.Quantity)
	}

}

func TestCancelNonexistentOrder(t *testing.T) {
	engine := matching.NewEngine()
	err := engine.Cancel("test", domain.NewOrderID())

	if err != matching.ErrOrderNotFound {
		t.Errorf("Cancel() result = '%v', want '%v'",
			err, matching.ErrOrderNotFound)
	}
}

func TestDoubleCancelOrder(t *testing.T) {
	engine := matching.NewEngine()

	instrumentID := domain.InstrumentId("test")

	order := domain.NewOrder(
		instrumentID, domain.Buy, 1000, 10)

	orderID := order.Id

	submitOrder(t, engine, order)
	err := engine.Cancel(instrumentID, orderID)
	if err != nil {
		t.Errorf("Cancel() result = '%v', want '%v'",
			err, nil)
	}

	err = engine.Cancel(instrumentID, orderID)
	if err != matching.ErrOrderNotFound {
		t.Errorf("Cancel() result = '%v', want '%v'",
			err, matching.ErrOrderNotFound)
	}
}
