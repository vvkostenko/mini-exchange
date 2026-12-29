package matching

import "errors"

var (
	ErrInvalidOrder   = errors.New("invalid order")
	ErrOrderNotFound  = errors.New("order not found")
	ErrDuplicateOrder = errors.New("active order ID already exists")
)
