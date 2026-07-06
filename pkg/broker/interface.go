// Package broker defines the broker adapter interface.
// All broker implementations (paper, CTP, Binance, etc.) implement this interface,
// allowing strategies to be broker-agnostic.
package broker

import "github.com/WenDongGuo/wd_quant_trade/pkg/market"

// Adapter is the interface for broker/exchange connectivity.
type Adapter interface {
	// ID returns a unique identifier for this broker adapter.
	ID() string

	// Name returns a human-readable name (e.g., "CTP", "Binance", "Paper").
	Name() string

	// Connect establishes connection to the broker.
	Connect() error

	// Disconnect gracefully closes the connection.
	Disconnect() error

	// IsConnected returns the current connection status.
	IsConnected() bool

	// PlaceOrder submits an order to the broker.
	PlaceOrder(order *market.Order) (*market.Order, error)

	// CancelOrder cancels an open order.
	CancelOrder(orderID string) error

	// QueryOrders returns all open orders.
	QueryOrders() ([]market.Order, error)

	// QueryPositions returns current positions.
	QueryPositions() ([]market.Position, error)

	// QueryAccount returns account information.
	QueryAccount() (*market.AccountInfo, error)

	// Orders returns a channel of order status updates.
	Orders() <-chan market.Order
}
