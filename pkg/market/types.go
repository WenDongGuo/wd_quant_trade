// Package market defines the core data models for the quant trading system.
package market

import "time"

// ---- Enums ----

type EventType string

const (
	EventTick      EventType = "tick"
	EventBar       EventType = "bar"
	EventOrderBook EventType = "orderbook"
	EventTrade     EventType = "trade"
	EventSignal    EventType = "signal"
	EventOrder     EventType = "order"
)

type BuySell string

const (
	Buy  BuySell = "buy"
	Sell BuySell = "sell"
)

type OrderStatus string

const (
	OrderPending     OrderStatus = "pending"
	OrderSubmitted   OrderStatus = "submitted"
	OrderPartialFill OrderStatus = "partial_filled"
	OrderFilled      OrderStatus = "filled"
	OrderCancelled   OrderStatus = "cancelled"
	OrderRejected    OrderStatus = "rejected"
)

type TimeFrame string

const (
	Minute1  TimeFrame = "1min"
	Minute5  TimeFrame = "5min"
	Minute15 TimeFrame = "15min"
	Minute60 TimeFrame = "60min"
	Day      TimeFrame = "1d"
	Week     TimeFrame = "1w"
)

// ---- Data Models ----

// TickData represents a single trade tick.
type TickData struct {
	Symbol    string    `json:"symbol"`
	Exchange  string    `json:"exchange"`
	Price     float64   `json:"price"`
	Volume    int64     `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}

// BarData represents an OHLCV bar (any timeframe).
type BarData struct {
	Symbol    string    `json:"symbol"`
	Exchange  string    `json:"exchange"`
	TimeFrame TimeFrame `json:"timeframe"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	Timestamp time.Time `json:"timestamp"`
}

// OrderBookData represents a snapshot of the order book.
type OrderBookData struct {
	Symbol    string      `json:"symbol"`
	Exchange  string      `json:"exchange"`
	Bids      []PriceLevel `json:"bids"`
	Asks      []PriceLevel `json:"asks"`
	Timestamp time.Time   `json:"timestamp"`
}

type PriceLevel struct {
	Price  float64 `json:"price"`
	Volume float64 `json:"volume"`
}

// MarketEvent is the unified event type flowing through the system.
type MarketEvent struct {
	Type      EventType   `json:"type"`
	Symbol    string      `json:"symbol"`
	Exchange  string      `json:"exchange"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// ---- Domain Models ----

// Order represents a trading order.
type Order struct {
	ID         string      `json:"id"`
	Symbol     string      `json:"symbol"`
	Exchange   string      `json:"exchange"`
	Side       BuySell     `json:"side"`
	Price      float64     `json:"price"`   // 0 = market order
	Quantity   float64     `json:"quantity"`
	Filled     float64     `json:"filled"`
	Status     OrderStatus `json:"status"`
	CreateTime time.Time   `json:"create_time"`
	UpdateTime time.Time   `json:"update_time"`
	Tags       map[string]string `json:"tags,omitempty"`
}

// Signal is the output of a strategy.
type Signal struct {
	StrategyID string  `json:"strategy_id"`
	Symbol     string  `json:"symbol"`
	Exchange   string  `json:"exchange"`
	Direction  BuySell `json:"direction"`
	Price      float64 `json:"price"`    // 0 = market
	Quantity   float64 `json:"quantity"`
	Tags       map[string]string `json:"tags,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

// Position represents a current holding.
type Position struct {
	Symbol         string  `json:"symbol"`
	Exchange       string  `json:"exchange"`
	Direction      BuySell `json:"direction"`
	Quantity       float64 `json:"quantity"`
	AvgCost        float64 `json:"avg_cost"`
	CurrentPrice   float64 `json:"current_price"`
	UnrealizedPnL  float64 `json:"unrealized_pnl"`
}

// AccountInfo represents account summary.
type AccountInfo struct {
	TotalEquity   float64 `json:"total_equity"`
	Cash          float64 `json:"cash"`
	Frozen        float64 `json:"frozen"`
	MarginUsed    float64 `json:"margin_used"`
}

// Trade represents a completed trade record.
type Trade struct {
	ID         string    `json:"id"`
	OrderID    string    `json:"order_id"`
	Symbol     string    `json:"symbol"`
	Side       BuySell   `json:"side"`
	Price      float64   `json:"price"`
	Quantity   float64   `json:"quantity"`
	Commission float64   `json:"commission"`
	PnL        float64   `json:"pnl"`
	Timestamp  time.Time `json:"timestamp"`
}
