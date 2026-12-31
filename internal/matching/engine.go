package matching

import (
	"github.com/vvkostenko/mini-exchange/internal/domain"
)

type Engine struct {
	books          map[domain.InstrumentId]*OrderBook
	activeOrderIDs map[domain.OrderID]struct{}
}

func NewEngine() *Engine {
	return &Engine{
		books:          make(map[domain.InstrumentId]*OrderBook),
		activeOrderIDs: make(map[domain.OrderID]struct{}),
	}
}

func (e *Engine) Submit(
	order domain.Order,
) (SubmitResult, error) {
	if order.Id == domain.NilOrderID() ||
		order.InstrumentId == "" ||
		order.PriceTicks < 0 ||
		order.Quantity <= 0 ||
		(order.Side != domain.Buy && order.Side != domain.Sell) {
		return SubmitResult{}, ErrInvalidOrder
	}

	if _, exists := e.activeOrderIDs[order.Id]; exists {
		return SubmitResult{}, ErrDuplicateOrder
	}

	book := e.getBook(order.InstrumentId)
	bookOrder := newBookOrder(order)

	var result SubmitResult
	var err error
	switch order.Side {
	case domain.Buy:
		result, err = e.matchBuy(book, bookOrder)
	case domain.Sell:
		result, err = e.matchSell(book, bookOrder)
	default:
		return SubmitResult{}, ErrInvalidOrder
	}
	if err != nil {
		return result, err
	}

	if result.RemainingQty > 0 {
		if err := book.Add(bookOrder); err != nil {
			return SubmitResult{}, err
		}
		e.activeOrderIDs[order.Id] = struct{}{}
	}

	return result, nil
}

func (e *Engine) Cancel(
	instrumentID domain.InstrumentId,
	orderID domain.OrderID,
) error {
	book, exists := e.books[instrumentID]

	if !exists || !book.Remove(orderID) {
		return ErrOrderNotFound
	}

	delete(e.activeOrderIDs, orderID)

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
			result.RemainingQty = taker.remainingQty
			return result, err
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
			result.RemainingQty = taker.remainingQty
			return result, err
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

		delete(e.activeOrderIDs, maker.order.Id)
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
