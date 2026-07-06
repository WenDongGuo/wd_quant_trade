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

	fastPeriod int
	slowPeriod int

	fastValues []float64
	slowValues []float64
	fastMA     float64
	slowMA     float64
	prevFastMA float64
	prevSlowMA float64
	barCount   int

	position float64      // current quantity held
	signals  []market.Signal // signals generated since last reset
	bar      *market.BarData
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
	m.signals = nil
	return nil
}

func (m *MACross) OnBar(bar *market.BarData) {
	m.barCount++
	m.bar = bar

	// Accumulate close prices
	closePrice := bar.Close
	m.fastValues = append(m.fastValues, closePrice)
	m.slowValues = append(m.slowValues, closePrice)

	// Sliding window
	if len(m.fastValues) > m.fastPeriod {
		m.fastValues = m.fastValues[1:]
	}
	if len(m.slowValues) > m.slowPeriod {
		m.slowValues = m.slowValues[1:]
	}

	// Need enough data for both MAs
	if len(m.fastValues) < m.fastPeriod || len(m.slowValues) < m.slowPeriod {
		return
	}

	// Shift previous values
	m.prevFastMA = m.fastMA
	m.prevSlowMA = m.slowMA

	// Calculate current MAs
	m.fastMA = average(m.fastValues)
	m.slowMA = average(m.slowValues)

	// Detect crossovers and generate signals
	if m.barCount > m.slowPeriod+1 {
		quantity := 1000.0 // fixed quantity per trade

		// Golden cross: fast crosses above slow → BUY
		if m.prevFastMA <= m.prevSlowMA && m.fastMA > m.slowMA {
			// If holding short, close first (not used for long-only)
			if m.position < 0 {
				m.signals = append(m.signals, market.Signal{
					StrategyID: m.id,
					Symbol:     bar.Symbol,
					Exchange:   bar.Exchange,
					Direction:  market.Buy,
					Price:      bar.Close,
					Quantity:   -m.position,
					Timestamp:  bar.Timestamp,
				})
			}
			// Enter long
			if m.position <= 0 {
				m.signals = append(m.signals, market.Signal{
					StrategyID: m.id,
					Symbol:     bar.Symbol,
					Exchange:   bar.Exchange,
					Direction:  market.Buy,
					Price:      bar.Close,
					Quantity:   quantity,
					Timestamp:  bar.Timestamp,
				})
			}
		}

		// Death cross: fast crosses below slow → SELL
		if m.prevFastMA >= m.prevSlowMA && m.fastMA < m.slowMA {
			// Close long position
			if m.position > 0 {
				m.signals = append(m.signals, market.Signal{
					StrategyID: m.id,
					Symbol:     bar.Symbol,
					Exchange:   bar.Exchange,
					Direction:  market.Sell,
					Price:      bar.Close,
					Quantity:   m.position,
					Timestamp:  bar.Timestamp,
				})
			}
		}
	}
}

func (m *MACross) OnTick(tick *market.TickData) {}

func (m *MACross) OnOrder(order *market.Order) {
	if order.Status == market.OrderFilled {
		if order.Side == market.Buy {
			m.position += order.Filled
		} else {
			m.position -= order.Filled
		}
	}
}

func (m *MACross) OnExit() {}

// PopSignals returns all accumulated signals since last call and clears the buffer.
func (m *MACross) PopSignals() []market.Signal {
	signals := m.signals
	m.signals = nil
	return signals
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
