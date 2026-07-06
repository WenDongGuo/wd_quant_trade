// Package broker: paper implements a simulated broker for backtesting and paper trading.
package broker

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
)

// PaperAdapter implements broker.Adapter with simulated matching.
// Orders are filled against the latest market price with configurable slippage.
type PaperAdapter struct {
	id        string
	name      string
	cash      float64
	positions map[string]*market.Position // symbol -> position
	orders    map[string]*market.Order    // orderID -> order
	ordersCh  chan market.Order
	trades    []market.Trade
	mu        sync.RWMutex

	// config
	SlippagePct float64 // e.g. 0.001 = 0.1% slippage
	CommissionPct float64
	LatencyMs   int // simulated fill delay

	// latest prices for fill simulation
	latestPrices map[string]float64
}

func NewPaperAdapter(id string, cash float64) *PaperAdapter {
	return &PaperAdapter{
		id:           id,
		name:         "Paper",
		cash:         cash,
		positions:    make(map[string]*market.Position),
		orders:       make(map[string]*market.Order),
		ordersCh:     make(chan market.Order, 100),
		latestPrices: make(map[string]float64),
		SlippagePct:  0.001,
		CommissionPct: 0.0003,
		LatencyMs:     0,
	}
}

func (p *PaperAdapter) ID() string               { return p.id }
func (p *PaperAdapter) Name() string              { return p.name }
func (p *PaperAdapter) Connect() error             { return nil }
func (p *PaperAdapter) Disconnect() error           { return nil }
func (p *PaperAdapter) IsConnected() bool           { return true }
func (p *PaperAdapter) Orders() <-chan market.Order { return p.ordersCh }

// UpdatePrice feeds in the latest market price for fill simulation.
func (p *PaperAdapter) UpdatePrice(symbol string, price float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.latestPrices[symbol] = price
}

func (p *PaperAdapter) PlaceOrder(order *market.Order) (*market.Order, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()
	order.CreateTime = now
	order.UpdateTime = now
	order.Status = market.OrderSubmitted

	// Find fill price
	price, ok := p.latestPrices[order.Symbol]
	if !ok {
		order.Status = market.OrderRejected
		p.orders[order.ID] = order
		return order, fmt.Errorf("no price data for %s", order.Symbol)
	}

	// Apply slippage
	if order.Side == market.Buy {
		price = price * (1 + p.SlippagePct)
	} else {
		price = price * (1 - p.SlippagePct)
	}

	// Simulate fill
	fillQty := order.Quantity
	commission := fillQty * price * p.CommissionPct
	cost := fillQty * price + commission

	if order.Side == market.Buy {
		if cost > p.cash {
			// Partial fill
			maxBuy := math.Floor(p.cash / (price * (1 + p.CommissionPct)))
			if maxBuy <= 0 {
				order.Status = market.OrderRejected
				p.orders[order.ID] = order
				return order, fmt.Errorf("insufficient funds")
			}
			fillQty = maxBuy
			commission = fillQty * price * p.CommissionPct
			cost = fillQty * price + commission
		}
		p.cash -= cost

		// Update position
		pos, exists := p.positions[order.Symbol]
		if exists {
			totalQty := pos.Quantity + fillQty
			totalCost := pos.Quantity*pos.AvgCost + fillQty*price
			pos.AvgCost = totalCost / totalQty
			pos.Quantity = totalQty
		} else {
			p.positions[order.Symbol] = &market.Position{
				Symbol:    order.Symbol,
				Direction: market.Buy,
				Quantity:  fillQty,
				AvgCost:   price,
			}
		}
	} else {
		pos, exists := p.positions[order.Symbol]
		if !exists || pos.Quantity < fillQty {
			order.Status = market.OrderRejected
			p.orders[order.ID] = order
			return order, fmt.Errorf("insufficient position")
		}
		pos.Quantity -= fillQty
		p.cash += fillQty*price - commission
		if pos.Quantity == 0 {
			delete(p.positions, order.Symbol)
		}
	}

	order.Price = price
	order.Filled = fillQty
	order.Status = market.OrderFilled
	order.UpdateTime = now
	p.orders[order.ID] = order

	// Send update async
	go func() {
		p.ordersCh <- *order
	}()

	return order, nil
}

func (p *PaperAdapter) CancelOrder(orderID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if o, ok := p.orders[orderID]; ok && o.Status == market.OrderSubmitted {
		o.Status = market.OrderCancelled
		o.UpdateTime = time.Now()
	}
	return nil
}

func (p *PaperAdapter) QueryOrders() ([]market.Order, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make([]market.Order, 0, len(p.orders))
	for _, o := range p.orders {
		if o.Status == market.OrderSubmitted || o.Status == market.OrderPartialFill {
			result = append(result, *o)
		}
	}
	return result, nil
}

func (p *PaperAdapter) QueryPositions() ([]market.Position, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make([]market.Position, 0, len(p.positions))
	for _, pos := range p.positions {
		// Update current price
		if price, ok := p.latestPrices[pos.Symbol]; ok {
			pos.CurrentPrice = price
			pos.UnrealizedPnL = pos.Quantity * (price - pos.AvgCost)
		}
		result = append(result, *pos)
	}
	return result, nil
}

func (p *PaperAdapter) QueryAccount() (*market.AccountInfo, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	totalEquity := p.cash
	for _, pos := range p.positions {
		// Use latest market price for CurrentPrice
		currentPrice := pos.CurrentPrice
		if price, ok := p.latestPrices[pos.Symbol]; ok {
			currentPrice = price
		}
		totalEquity += pos.Quantity * currentPrice
	}
	return &market.AccountInfo{
		TotalEquity: totalEquity,
		Cash:        p.cash,
	}, nil
}
