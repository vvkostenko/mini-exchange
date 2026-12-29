package domain

import "uuid"

type Side uint8

const (
	Buy Side = iota
	Sell
)

type Order struct {
	Id           uuid.UUID
	InstrumentId InstrumentId
	Side         Side
	PriceTicks   int64
	Quantity     int64
}

func NewOrder(
	instrumentId InstrumentId,
	side Side,
	priceTicks int64,
	quantity int64,
) Order {
	return Order{
		Id:           uuid.NewV7(),
		InstrumentId: instrumentId,
		Side:         side,
		PriceTicks:   priceTicks,
		Quantity:     quantity,
	}
}
