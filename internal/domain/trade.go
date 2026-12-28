package domain

import "uuid"

type Trade struct {
	Id           uuid.UUID
	MakerOrderId uuid.UUID
	TakerOrderId uuid.UUID
	PriceTicks   int64
	Quantity     int64
}
