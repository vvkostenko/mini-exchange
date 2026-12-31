package domain

import "uuid"

type TradeID uuid.UUID

func NewTradeID() TradeID {
	return TradeID(uuid.NewV7())
}

func NilTradeID() TradeID {
	return TradeID(uuid.Nil())
}

type Trade struct {
	Id           TradeID
	MakerOrderId OrderID
	TakerOrderId OrderID
	PriceTicks   int64
	Quantity     int64
}

type TradeParams struct {
	MakerOrderId OrderID
	TakerOrderId OrderID
	PriceTicks   int64
	Quantity     int64
}

func NewTrade(params TradeParams) Trade {
	return Trade{
		Id:           NewTradeID(),
		MakerOrderId: params.MakerOrderId,
		TakerOrderId: params.TakerOrderId,
		PriceTicks:   params.PriceTicks,
		Quantity:     params.Quantity,
	}
}
