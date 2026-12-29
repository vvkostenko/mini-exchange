package matching

import (
	"uuid"

	"github.com/vvkostenko/mini-exchange/internal/domain"
)

type Engine struct {
	books map[domain.InstrumentId]*OrderBook
}

func NewEngine() *Engine {
	return &Engine{
		books: make(map[domain.InstrumentId]*OrderBook),
	}
}

func (e *Engine) Submit(
	order domain.Order,
) (SubmitResult, error) {
	if order.Id == uuid.Nil() ||
		order.InstrumentId == "" ||
		order.PriceTicks < 0 ||
		order.Quantity <= 0 ||
		(order.Side != domain.Buy && order.Side != domain.Sell) {
		return SubmitResult{}, ErrInvalidOrder
	}

	book := e.getBook(order.InstrumentId)
	bookOrder := newBookOrder(order)

	var result SubmitResult
	switch order.Side {
	case domain.Buy:
		result, _ = e.matchBuy(book, bookOrder)
	case domain.Sell:
		result, _ = e.matchSell(book, bookOrder)
	default:
		return SubmitResult{}, ErrInvalidOrder
	}

	if result.RemainingQty > 0 {
		if err := book.Add(bookOrder); err != nil {
			return SubmitResult{}, err
		}
	}

	return result, nil
}

func (e *Engine) Cancel() error {
	return nil
}

func (e *Engine) getBook(
	instrumentId domain.InstrumentId) *OrderBook {
	book, exists := e.books[instrumentId]

	if !exists {
		book = NewOrderBook()
		e.books[instrumentId] = book
	}

	return book
}

func (e *Engine) matchBuy(
	book *OrderBook,
	taker *bookOrder,
) (SubmitResult, error) {
	var result SubmitResult

	for taker.remainingQty > 0 {
		maker := book.BestAsk()
		if maker == nil {
			break
		}

		if taker.order.PriceTicks < maker.order.PriceTicks {
			break
		}

		trade, err := e.executeTrade(book, taker, maker)
		if err != nil {
			return SubmitResult{}, err
		}

		result.Trades = append(result.Trades, trade)
	}

	result.RemainingQty = taker.remainingQty
	return result, nil
}

func (e *Engine) matchSell(
	book *OrderBook,
	taker *bookOrder,
) (SubmitResult, error) {
	var result SubmitResult

	for taker.remainingQty > 0 {
		maker := book.BestBid()
		if maker == nil {
			break
		}

		if taker.order.PriceTicks > maker.order.PriceTicks {
			break
		}

		trade, err := e.executeTrade(book, taker, maker)
		if err != nil {
			return SubmitResult{}, err
		}

		result.Trades = append(result.Trades, trade)
	}

	result.RemainingQty = taker.remainingQty
	return result, nil
}

func (e *Engine) executeTrade(
	book *OrderBook,
	taker *bookOrder,
	maker *bookOrder,
) (domain.Trade, error) {

	quantity := min(taker.remainingQty, maker.remainingQty)

	if maker.remainingQty == quantity {
		if !book.Remove(maker.order.Id) {
			return domain.Trade{}, ErrOrderNotFound
		}
	} else {
		maker.remainingQty -= quantity
	}

	taker.remainingQty -= quantity

	trade := domain.NewTrade(
		domain.TradeParams{
			MakerOrderId: maker.order.Id,
			TakerOrderId: taker.order.Id,
			PriceTicks:   maker.order.PriceTicks,
			Quantity:     quantity,
		})

	return trade, nil
}
