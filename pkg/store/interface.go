// Package store defines the data persistence interfaces.
package store

import (
	"time"
	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
)

// DataStore is the interface for storing and retrieving market data.
type DataStore interface {
	// WriteBars stores OHLCV bars.
	WriteBars(bars []market.BarData) error

	// WriteTicks stores tick data.
	WriteTicks(ticks []market.TickData) error

	// QueryBars retrieves bars for a symbol within a time range.
	QueryBars(symbol string, start, end time.Time, tf market.TimeFrame) ([]market.BarData, error)

	// QueryTicks retrieves ticks for a symbol within a time range.
	QueryTicks(symbol string, start, end time.Time) ([]market.TickData, error)

	// LatestBar returns the most recent bar for a symbol and timeframe.
	LatestBar(symbol string, tf market.TimeFrame) (*market.BarData, error)

	// LatestTick returns the most recent tick for a symbol.
	LatestTick(symbol string) (*market.TickData, error)

	// Symbols returns all symbols available in the store.
	Symbols() ([]string, error)

	// Close cleans up store resources.
	Close() error
}

// TradeStore stores completed trade records.
type TradeStore interface {
	// SaveTrade records a completed trade.
	SaveTrade(trade *market.Trade) error

	// QueryTrades retrieves trades within a time range.
	QueryTrades(start, end time.Time) ([]market.Trade, error)

	// AllTrades returns all trades.
	AllTrades() ([]market.Trade, error)
}
