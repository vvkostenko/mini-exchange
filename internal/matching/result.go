package matching

import "github.com/vvkostenko/mini-exchange/internal/domain"

type SubmitResult struct {
	Trades       []domain.Trade
	RemainingQty int64
}
