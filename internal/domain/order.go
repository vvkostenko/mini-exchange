package domain

import "uuid"

type Side uint8

const (
	Buy Side = iota
	Sell
)

type OrderID uuid.UUID

func NewOrderID() OrderID {
	return OrderID(uuid.NewV7())
}

func NilOrderID() OrderID {
	return OrderID(uuid.Nil())
}

type Order struct {
	Id           OrderID
	InstrumentId InstrumentId
	Side         Side
	PriceTicks   int64
	Quantity     int64
}

func (o Order) IsValid() bool {
	return o.Id != NilOrderID() &&
		o.PriceTicks >= 0 &&
		o.Quantity > 0 &&
		(o.Side == Buy || o.Side == Sell)
}

func NewOrder(
	instrumentId InstrumentId,
	side Side,
	priceTicks int64,
	quantity int64,
) Order {
	return Order{
		Id:           NewOrderID(),
		InstrumentId: instrumentId,
		Side:         side,
		PriceTicks:   priceTicks,
		Quantity:     quantity,
	}
}
