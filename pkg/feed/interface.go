// Package feed defines the data source interfaces for market data ingestion.
package feed

import (
	"time"
	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
)

// DataSource is the interface for all market data providers.
// Implementations include: CSV files, AkShare API, CTP, Binance WebSocket, etc.
type DataSource interface {
	// Name returns a unique identifier for this data source.
	Name() string

	// Subscribe starts receiving data for the given symbols.
	Subscribe(symbols []string) error

	// Unsubscribe stops receiving data for the given symbols.
	Unsubscribe(symbols []string) error

	// Events returns a channel of unified market events.
	Events() <-chan market.MarketEvent

	// Start begins data ingestion. Must be called after Subscribe.
	Start() error

	// Stop gracefully shuts down the data source.
	Stop() error
}

// HistoricalDataSource extends DataSource for backtesting.
// It replays historical data at a controllable speed.
type HistoricalDataSource interface {
	DataSource

	// SetSpeed controls replay speed. 0 = as fast as possible, 1 = real-time.
	SetSpeed(multiplier float64)

	// Seek jumps to a specific time in the historical data.
	Seek(t time.Time) error

	// Range returns the time range of available data.
	Range() (start, end time.Time, err error)
}
