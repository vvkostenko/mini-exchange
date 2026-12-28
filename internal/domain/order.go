package domain

import "uuid"

type Side uint8

const (
	Buy Side = iota
	Sell
)

type Order struct {
	Id         uuid.UUID
	Side       Side
	PriceTicks int64
	Quantity   int64
}
