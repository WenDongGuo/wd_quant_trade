// Package feed implements data source providers.
package feed

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/WenDongGuo/wd_quant_trade/pkg/market"
)

// LoadBarsFromCSV reads OHLCV bar data from a CSV file.
// Expected CSV format (header required): date,open,high,low,close,volume
// date format: YYYY-MM-DD
func LoadBarsFromCSV(path string, symbol string, exchange string, timeframe market.TimeFrame) ([]market.BarData, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv %s: %w", path, err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv %s: %w", path, err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("csv %s: need at least header + 1 row", path)
	}

	// Validate header
	header := records[0]
	expectedHeaders := []string{"date", "open", "high", "low", "close", "volume"}
	if len(header) < 6 {
		return nil, fmt.Errorf("csv %s: expected 6 columns, got %d", path, len(header))
	}
	for i, h := range expectedHeaders {
		if strings.ToLower(strings.TrimSpace(header[i])) != h {
			return nil, fmt.Errorf("csv %s: column %d expected %q, got %q", path, i, h, header[i])
		}
	}

	rows := records[1:]
	bars := make([]market.BarData, 0, len(rows))

	for _, row := range rows {
		if len(row) < 6 {
			continue
		}

		t, err := time.Parse("2006-01-02", strings.TrimSpace(row[0]))
		if err != nil {
			return nil, fmt.Errorf("parse date %q: %w", row[0], err)
		}

		open, _ := strconv.ParseFloat(strings.TrimSpace(row[1]), 64)
		high, _ := strconv.ParseFloat(strings.TrimSpace(row[2]), 64)
		low, _ := strconv.ParseFloat(strings.TrimSpace(row[3]), 64)
		close_, _ := strconv.ParseFloat(strings.TrimSpace(row[4]), 64)
		volume, _ := strconv.ParseInt(strings.TrimSpace(row[5]), 10, 64)

		bars = append(bars, market.BarData{
			Symbol:    symbol,
			Exchange:  exchange,
			TimeFrame: timeframe,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     close_,
			Volume:    volume,
			Timestamp: t,
		})
	}

	return bars, nil
}
