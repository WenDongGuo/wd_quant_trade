// Package backtest implements the historical backtesting engine.
package backtest

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
	"github.com/WenDongGuo/wd_quant_trade/pkg/strategy"
	"github.com/WenDongGuo/wd_quant_trade/pkg/broker"
)

// SignalProvider is an optional interface strategies can implement
// to expose signals generated during OnBar/OnTick calls.
type SignalProvider interface {
	PopSignals() []market.Signal
}

// Engine replays historical bars through strategies and records equity.
type Engine struct {
	bars       []market.BarData
	strategies []strategy.Strategy
	paper      *broker.PaperAdapter
	results    *Results
	orderIDSeq int64
}

type Results struct {
	StartTime       time.Time
	EndTime         time.Time
	InitialCapital  float64
	FinalEquity     float64
	TotalReturn     float64
	MaxDrawdown     float64
	TotalTrades     int
	WinTrades       int
	WinRate         float64
	SharpeRatio     float64
	EquityCurve     []EquityPoint
	Trades          []TradeRecord
}

type EquityPoint struct {
	Time   time.Time
	Equity float64
}

// TradeRecord records a completed buy→sell round-trip.
type TradeRecord struct {
	EntryTime   time.Time
	ExitTime    time.Time
	EntryPrice  float64
	ExitPrice   float64
	Quantity    float64
	PnL         float64
	ReturnPct   float64
	BarsHeld    int
}

func NewEngine(initialCapital float64) *Engine {
	return &Engine{
		paper:   broker.NewPaperAdapter("backtest", initialCapital),
		results: &Results{InitialCapital: initialCapital},
	}
}

func (e *Engine) SetData(bars []market.BarData) {
	e.bars = bars
	sort.Slice(e.bars, func(i, j int) bool {
		return e.bars[i].Timestamp.Before(e.bars[j].Timestamp)
	})
}

func (e *Engine) AddStrategy(s strategy.Strategy) {
	e.strategies = append(e.strategies, s)
}

func (e *Engine) Results() *Results { return e.results }

func (e *Engine) Run() (*Results, error) {
	if len(e.bars) == 0 {
		return nil, fmt.Errorf("no data")
	}

	// Init strategies
	for _, s := range e.strategies {
		if err := s.OnInit(); err != nil {
			return nil, fmt.Errorf("strategy %s: %w", s.ID(), err)
		}
	}

	e.results.StartTime = e.bars[0].Timestamp
	e.results.EndTime = e.bars[len(e.bars)-1].Timestamp

	// Track open positions for trade recording
	type openTrade struct {
		entryTime  time.Time
		entryPrice float64
		quantity   float64
		entryBar   int
	}
	var openTrades []openTrade

	for barIdx, bar := range e.bars {
		e.paper.UpdatePrice(bar.Symbol, bar.Close)

		// Run strategies on bar
		for _, s := range e.strategies {
			s.OnBar(&bar)

			// Check for signals
			if sp, ok := s.(SignalProvider); ok {
				signals := sp.PopSignals()
				for _, sig := range signals {
					order := e.signalToOrder(&sig)
					filled, err := e.paper.PlaceOrder(order)
					if err != nil {
						continue // skip rejected orders
					}

					// Notify strategy about order fill
					s.OnOrder(filled)

					// Track trade for performance reporting
					if filled.Side == market.Buy && filled.Filled > 0 {
						openTrades = append(openTrades, openTrade{
							entryTime:  bar.Timestamp,
							entryPrice: filled.Price,
							quantity:   filled.Filled,
							entryBar:   barIdx,
						})
					} else if filled.Side == market.Sell && filled.Filled > 0 {
						// Match against open trades (FIFO)
						remaining := filled.Filled
						for remaining > 0 && len(openTrades) > 0 {
							ot := &openTrades[0]
							closeQty := math.Min(remaining, ot.quantity)
							pnl := closeQty * (filled.Price - ot.entryPrice)
							returnPct := (filled.Price - ot.entryPrice) / ot.entryPrice

							e.results.Trades = append(e.results.Trades, TradeRecord{
								EntryTime:  ot.entryTime,
								ExitTime:   bar.Timestamp,
								EntryPrice: ot.entryPrice,
								ExitPrice:  filled.Price,
								Quantity:   closeQty,
								PnL:        pnl,
								ReturnPct:  returnPct,
								BarsHeld:   barIdx - ot.entryBar,
							})
							if pnl > 0 {
								e.results.WinTrades++
							}
							e.results.TotalTrades++

							ot.quantity -= closeQty
							remaining -= closeQty
							if ot.quantity <= 0 {
								openTrades = openTrades[1:]
							}
						}
					}
				}
			}
		}

		// Record equity point
		acc, _ := e.paper.QueryAccount()
		e.results.EquityCurve = append(e.results.EquityCurve, EquityPoint{
			Time:   bar.Timestamp,
			Equity: acc.TotalEquity,
		})
	}

	// Shutdown strategies
	for _, s := range e.strategies {
		s.OnExit()
	}

	e.calculate()
	return e.results, nil
}

func (e *Engine) signalToOrder(sig *market.Signal) *market.Order {
	e.orderIDSeq++
	return &market.Order{
		ID:       fmt.Sprintf("bt-%d", e.orderIDSeq),
		Symbol:   sig.Symbol,
		Exchange: sig.Exchange,
		Side:     sig.Direction,
		Price:    sig.Price,
		Quantity: sig.Quantity,
	}
}

func (e *Engine) calculate() {
	eq := e.results.EquityCurve
	if len(eq) < 2 {
		return
	}

	e.results.FinalEquity = eq[len(eq)-1].Equity
	e.results.TotalReturn = (e.results.FinalEquity - e.results.InitialCapital) / e.results.InitialCapital

	// Max drawdown
	peak := eq[0].Equity
	for _, p := range eq {
		if p.Equity > peak {
			peak = p.Equity
		}
		dd := (peak - p.Equity) / peak
		if dd > e.results.MaxDrawdown {
			e.results.MaxDrawdown = dd
		}
	}

	// Win rate
	if e.results.TotalTrades > 0 {
		e.results.WinRate = float64(e.results.WinTrades) / float64(e.results.TotalTrades)
	}

	// Sharpe ratio (daily)
	if len(eq) > 20 {
		returns := make([]float64, len(eq)-1)
		for i := 1; i < len(eq); i++ {
			returns[i-1] = (eq[i].Equity - eq[i-1].Equity) / eq[i-1].Equity
		}
		mean := 0.0
		for _, r := range returns {
			mean += r
		}
		mean /= float64(len(returns))

		var variance float64
		for _, r := range returns {
			diff := r - mean
			variance += diff * diff
		}
		variance /= float64(len(returns))
		std := math.Sqrt(variance)

		if std > 0 {
			// Annualized Sharpe (assuming daily returns, risk-free ≈ 0)
			e.results.SharpeRatio = (mean / std) * math.Sqrt(252)
		}
	}
}

func (r *Results) String() string {
	return fmt.Sprintf(`
═══ 回测报告 ═══
区间: %s → %s  (%d 个交易日)
初始资金: %.2f → 最终权益: %.2f
总收益: %+.2f%%   年化收益: %.2f%%
最大回撤: %.2f%%
交易次数: %d   胜率: %.1f%%
夏普比率: %.2f
═══════════════`,
		r.StartTime.Format("2006-01-02"),
		r.EndTime.Format("2006-01-02"),
		len(r.EquityCurve),
		r.InitialCapital, r.FinalEquity,
		r.TotalReturn*100, r.AnnualizedReturn()*100,
		r.MaxDrawdown*100,
		r.TotalTrades, r.WinRate*100,
		r.SharpeRatio)
}

func (r *Results) AnnualizedReturn() float64 {
	if len(r.EquityCurve) < 2 {
		return 0
	}
	days := r.EquityCurve[len(r.EquityCurve)-1].Time.Sub(r.EquityCurve[0].Time).Hours() / 24
	if days <= 0 {
		return 0
	}
	years := days / 365.0
	return math.Pow(1+r.TotalReturn, 1/years) - 1
}
