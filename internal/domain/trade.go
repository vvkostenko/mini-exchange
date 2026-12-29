package domain

import "uuid"

type Trade struct {
	Id           uuid.UUID
	MakerOrderId uuid.UUID
	TakerOrderId uuid.UUID
	PriceTicks   int64
	Quantity     int64
}

type TradeParams struct {
	MakerOrderId uuid.UUID
	TakerOrderId uuid.UUID
	PriceTicks   int64
	Quantity     int64
}

func NewTrade(params TradeParams) Trade {
	return Trade{
		Id:           uuid.NewV7(),
		MakerOrderId: params.MakerOrderId,
		TakerOrderId: params.TakerOrderId,
		PriceTicks:   params.PriceTicks,
		Quantity:     params.Quantity,
	}
}
