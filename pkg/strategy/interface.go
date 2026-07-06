// Package strategy defines the strategy interface for trading algorithms.
package strategy

import "github.com/WenDongGuo/wd_quant_trade/pkg/market"

// Strategy is the interface all trading strategies must implement.
// The same strategy code runs in both backtest and live trading.
type Strategy interface {
	// ID returns a unique identifier for this strategy instance.
	ID() string

	// Name returns a human-readable name.
	Name() string

	// OnInit is called once when the strategy is loaded.
	OnInit() error

	// OnBar is called on each new bar (any timeframe).
	OnBar(bar *market.BarData)

	// OnTick is called on each new tick. (Phase 2+)
	OnTick(tick *market.TickData)

	// OnOrder is called when an order's status changes.
	OnOrder(order *market.Order)

	// OnExit is called when the strategy is being shut down.
	OnExit()
}

// Engine manages the lifecycle of multiple strategies.
type Engine interface {
	// Register adds a strategy to the engine.
	Register(s Strategy) error

	// Start begins processing market events.
	Start() error

	// Stop gracefully stops all strategies.
	Stop()

	// Signals returns the channel where strategy signals are emitted.
	Signals() <-chan market.Signal
}
