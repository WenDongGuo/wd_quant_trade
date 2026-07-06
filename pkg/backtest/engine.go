// Package backtest implements the historical backtesting engine.
package backtest

import (
	"fmt"
	"sort"
	"time"

	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
	"github.com/WenDongGuo/wd_quant_trade/pkg/strategy"
	"github.com/WenDongGuo/wd_quant_trade/pkg/broker"
)

// Engine replays historical bars through strategies and records equity.
type Engine struct {
	bars       []market.BarData
	strategies []strategy.Strategy
	paper      *broker.PaperAdapter
	signals    []market.Signal
	results    *Results
}

type Results struct {
	StartTime      time.Time
	EndTime        time.Time
	InitialCapital float64
	FinalEquity    float64
	TotalReturn    float64
	MaxDrawdown    float64
	TotalTrades    int
	EquityCurve    []EquityPoint
}

type EquityPoint struct {
	Time   time.Time
	Equity float64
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

func (e *Engine) Signals() []market.Signal {
	return e.signals
}

func (e *Engine) Run() (*Results, error) {
	if len(e.bars) == 0 {
		return nil, fmt.Errorf("no data")
	}

	for _, s := range e.strategies {
		if err := s.OnInit(); err != nil {
			return nil, fmt.Errorf("strategy %s: %w", s.ID(), err)
		}
	}

	e.results.StartTime = e.bars[0].Timestamp
	e.results.EndTime = e.bars[len(e.bars)-1].Timestamp

	for _, bar := range e.bars {
		e.paper.UpdatePrice(bar.Symbol, bar.Close)

		// Run strategies
		for _, s := range e.strategies {
			s.OnBar(&bar)
		}

		// Record equity
		acc, _ := e.paper.QueryAccount()
		e.results.EquityCurve = append(e.results.EquityCurve, EquityPoint{
			Time:   bar.Timestamp,
			Equity: acc.TotalEquity,
		})
	}

	for _, s := range e.strategies {
		s.OnExit()
	}

	e.calc()
	return e.results, nil
}

func (e *Engine) calc() {
	eq := e.results.EquityCurve
	if len(eq) < 2 {
		return
	}
	e.results.FinalEquity = eq[len(eq)-1].Equity
	e.results.TotalReturn = (e.results.FinalEquity - e.results.InitialCapital) / e.results.InitialCapital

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
}

func (r *Results) String() string {
	return fmt.Sprintf(`
═══ 回测报告 ═══
区间: %s → %s
初始: %.2f → 最终: %.2f
收益: %+.2f%%  最大回撤: %.2f%%
交易: %d 次
═══════════════`,
		r.StartTime.Format("2006-01-02"),
		r.EndTime.Format("2006-01-02"),
		r.InitialCapital, r.FinalEquity,
		r.TotalReturn*100, r.MaxDrawdown*100,
		r.TotalTrades)
}
