// Package strategies: concrete strategy implementations.
package strategies

import (
	"fmt"
	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
)

// MACross implements a classic moving average crossover strategy.
// Buy when fast MA crosses above slow MA, sell when cross below.
type MACross struct {
	id       string
	symbol   string
	exchange string

	fastPeriod  int
	slowPeriod  int

	fastValues []float64
	slowValues []float64
	fastMA     float64
	slowMA     float64
	prevFastMA float64
	prevSlowMA float64
	barCount   int

	position float64 // current quantity held
}

func NewMACross(id, symbol, exchange string, fastPeriod, slowPeriod int) *MACross {
	return &MACross{
		id:         id,
		symbol:     symbol,
		exchange:   exchange,
		fastPeriod: fastPeriod,
		slowPeriod: slowPeriod,
	}
}

func (m *MACross) ID() string   { return m.id }
func (m *MACross) Name() string { return fmt.Sprintf("MA_%d_%d", m.fastPeriod, m.slowPeriod) }

func (m *MACross) OnInit() error {
	m.fastValues = make([]float64, 0, m.fastPeriod)
	m.slowValues = make([]float64, 0, m.slowPeriod)
	return nil
}

func (m *MACross) OnBar(bar *market.BarData) {
	m.barCount++

	// Accumulate values
	closePrice := bar.Close
	m.fastValues = append(m.fastValues, closePrice)
	m.slowValues = append(m.slowValues, closePrice)

	// Keep only needed values
	if len(m.fastValues) > m.fastPeriod {
		m.fastValues = m.fastValues[1:]
	}
	if len(m.slowValues) > m.slowPeriod {
		m.slowValues = m.slowValues[1:]
	}

	// Need enough data to calculate both MAs
	if len(m.fastValues) < m.fastPeriod || len(m.slowValues) < m.slowPeriod {
		return
	}

	// Calculate MAs
	m.prevFastMA = m.fastMA
	m.prevSlowMA = m.slowMA
	m.fastMA = average(m.fastValues)
	m.slowMA = average(m.slowValues)
}

func (m *MACross) OnTick(tick *market.TickData) {
	// Tick-level logic: not used in Phase 1
}

func (m *MACross) OnOrder(order *market.Order) {
	// Track fill status to update position
	if order.Status == market.OrderFilled {
		if order.Side == market.Buy {
			m.position += order.Filled
		} else {
			m.position -= order.Filled
		}
	}
}

func (m *MACross) OnExit() {}

// ShouldBuy returns true if fast MA crosses above slow MA (golden cross).
func (m *MACross) ShouldBuy() bool {
	if m.barCount < m.slowPeriod+1 {
		return false
	}
	return m.prevFastMA <= m.prevSlowMA && m.fastMA > m.slowMA
}

// ShouldSell returns true if fast MA crosses below slow MA (death cross).
func (m *MACross) ShouldSell() bool {
	if m.barCount < m.slowPeriod+1 {
		return false
	}
	return m.prevFastMA >= m.prevSlowMA && m.fastMA < m.slowMA
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
