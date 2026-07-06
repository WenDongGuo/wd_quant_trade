// Command backtest: run historical backtests with real market data.
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/WenDongGuo/wd_quant_trade/pkg/backtest"
	"github.com/WenDongGuo/wd_quant_trade/pkg/feed"
	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
	"github.com/WenDongGuo/wd_quant_trade/pkg/strategies"
)

func main() {
	fmt.Println("wd_quant_trade — 回测模式")
	fmt.Println("══════════════════════════")

	// 1. Load real data from CSV
	csvPath := "data/daily/000300.SH_daily.csv"
	if len(os.Args) > 1 {
		csvPath = os.Args[1]
	}

	bars, err := feed.LoadBarsFromCSV(csvPath, "000300.SH", "SSE", market.Day)
	if err != nil {
		log.Fatalf("加载数据失败: %v", err)
	}
	fmt.Printf("已加载 %d 条日K数据 (%s → %s)\n\n",
		len(bars),
		bars[0].Timestamp.Format("2006-01-02"),
		bars[len(bars)-1].Timestamp.Format("2006-01-02"))

	// 2. Filter date range (last 3 years for realistic test)
	startDate := time.Date(2023, 7, 1, 0, 0, 0, 0, time.UTC)
	filtered := make([]market.BarData, 0, len(bars))
	for _, bar := range bars {
		if !bar.Timestamp.Before(startDate) {
			filtered = append(filtered, bar)
		}
	}
	fmt.Printf("回测区间: %s → %s (%d 交易日)\n",
		filtered[0].Timestamp.Format("2006-01-02"),
		filtered[len(filtered)-1].Timestamp.Format("2006-01-02"),
		len(filtered))

	// 3. Create strategies
	// Test 3 different MA parameter sets
	strategiesList := []struct {
		id          string
		fast, slow  int
		desc        string
	}{
		{"ma5_20", 5, 20, "MA 5/20 (短期)"},
		{"ma10_30", 10, 30, "MA 10/30 (中期)"},
		{"ma20_60", 20, 60, "MA 20/60 (长期)"},
	}

	fmt.Println("\n策略:")
	for _, sc := range strategiesList {
		fmt.Printf("  %s: %s\n", sc.id, sc.desc)

		ma := strategies.NewMACross(sc.id, "000300.SH", "SSE", sc.fast, sc.slow)
		engine := backtest.NewEngine(1_000_000)
		engine.SetData(filtered)
		engine.AddStrategy(ma)

		results, err := engine.Run()
		if err != nil {
			log.Printf("  ❌ 回测失败: %v\n", err)
			continue
		}

		fmt.Printf("     收益: %+.2f%%  年化: %+.2f%%  最大回撤: %.2f%%\n",
			results.TotalReturn*100, results.AnnualizedReturn()*100, results.MaxDrawdown*100)
		fmt.Printf("     交易: %d 次  胜率: %.1f%%  夏普: %.2f\n",
			results.TotalTrades, results.WinRate*100, results.SharpeRatio)
	}
}

func init() {
	// Adjust date parsing for CSV data without timezones
	_ = time.Local
}
