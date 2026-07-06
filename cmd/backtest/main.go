// Command backtest: run historical backtests and output performance reports.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/WenDongGuo/wd_quant_trade/pkg/backtest"
	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
	"github.com/WenDongGuo/wd_quant_trade/pkg/strategies"
)

func main() {
	fmt.Println("wd_quant_trade — 回测模式")
	fmt.Println("══════════════════════════")

	// 1. Load data (hardcoded sample for Phase 1)
	bars := generateSampleData()

	// 2. Create strategy
	ma := strategies.NewMACross("ma1", "000300.SH", "SSE", 5, 20)

	// 3. Run backtest
	engine := backtest.NewEngine(1_000_000)
	engine.SetData(bars)
	engine.AddStrategy(ma)

	results, err := engine.Run()
	if err != nil {
		log.Fatalf("Backtest failed: %v", err)
	}

	fmt.Println(results.String())
	fmt.Printf("信号数: %d\n", len(engine.Signals()))

	// 4. Print first few bars and signals
	for i, bar := range bars[:5] {
		fmt.Printf("Bar %d: %s O=%.2f H=%.2f L=%.2f C=%.2f V=%d\n",
			i, bar.Timestamp.Format("2006-01-02"),
			bar.Open, bar.High, bar.Low, bar.Close, bar.Volume)
	}
}

// generateSampleData creates synthetic price data for development/testing.
func generateSampleData() []market.BarData {
	var bars []market.BarData
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	price := 3000.0

	for i := 0; i < 252; i++ { // ~1 trading year
		// Simple random walk
		change := (float64(i%7-3) * 10) + float64(i%5)*3
		price += change
		if price < 2000 {
			price = 2000
		}

		bar := market.BarData{
			Symbol:    "000300.SH",
			Exchange:  "SSE",
			TimeFrame: market.Day,
			Open:      price - 5,
			High:      price + 15,
			Low:       price - 10,
			Close:     price,
			Volume:    int64(100_000 + i*1000),
			Timestamp: start.AddDate(0, 0, i),
		}
		bars = append(bars, bar)
	}
	return bars
}
