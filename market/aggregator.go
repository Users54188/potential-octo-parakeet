package market

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Aggregator interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Subscribe(symbols []string) error
	GetSnapshot(ctx context.Context) (*MarketSnapshot, error)
}

type SinaAggregator struct {
	symbols    []string
	ticks      map[string]Tick
	klines     map[string][]KLine
	feed       *Feed
	httpClient *http.Client
	mu         sync.RWMutex
	running    bool
}

func NewSinaAggregator(symbols []string, feed *Feed) *SinaAggregator {
	return &SinaAggregator{
		symbols: symbols,
		ticks:   make(map[string]Tick),
		klines:  make(map[string][]KLine),
		feed:    feed,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type SinaQuoteResponse struct {
	Name   string
	Open   string
	PreClose string
	Price  string
	High   string
	Low    string
	Volume string
	Amount string
	Date   string
	Time   string
}

func (s *SinaAggregator) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("aggregator already running")
	}

	s.running = true

	go s.run(ctx)
	return nil
}

func (s *SinaAggregator) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.running = false
	return nil
}

func (s *SinaAggregator) Subscribe(symbols []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.symbols = symbols
	return nil
}

func (s *SinaAggregator) GetSnapshot(ctx context.Context) (*MarketSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	klinesCopy := make(map[string][]KLine)
	for sym, kls := range s.klines {
		klinesCopy[sym] = append([]KLine{}, kls...)
	}

	ticksCopy := make(map[string]Tick)
	for sym, tick := range s.ticks {
		ticksCopy[sym] = tick
	}

	return &MarketSnapshot{
		Symbols:   s.symbols,
		Ticks:     ticksCopy,
		KLines:    klinesCopy,
		Timestamp: time.Now(),
	}, nil
}

func (s *SinaAggregator) run(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.fetchAndProcessQuotes()
		}
	}
}

func (s *SinaAggregator) fetchAndProcessQuotes() {
	if len(s.symbols) == 0 {
		return
	}

	url := fmt.Sprintf("https://hq.sinajs.cn/list=%s", joinSymbols(s.symbols))

	resp, err := s.httpClient.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var buffer []byte
	resp.Body.Read(buffer)

	s.processQuotes(string(buffer))
}

func (s *SinaAggregator) processQuotes(data string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, symbol := range s.symbols {
		tick := parseSinaQuote(symbol, data)
		if tick != nil {
			s.ticks[symbol] = *tick

			kline := &KLine{
				Symbol:    symbol,
				Period:    "1m",
				Timestamp: tick.Timestamp,
				Open:      tick.Open,
				High:      tick.High,
				Low:       tick.Low,
				Close:     tick.Close,
				Volume:    tick.Volume,
			}

			closes := s.extractCloses(symbol)
			indicators := CalculateAllIndicators(closes)
			if indicators != nil {
				kline.Indicators = map[string]float64{
					"ma5":        indicators.MA5,
					"ma20":       indicators.MA20,
					"ma60":       indicators.MA60,
					"rsi":        indicators.RSI,
					"macd":       indicators.MACD,
					"macd_signal": indicators.MACDSignal,
					"macd_hist":  indicators.MACDHist,
					"bb_upper":   indicators.BBUpper,
					"bb_middle":  indicators.BBMiddle,
					"bb_lower":   indicators.BBLower,
				}
			}

			s.klines[symbol] = append(s.klines[symbol], *kline)
			if len(s.klines[symbol]) > 100 {
				s.klines[symbol] = s.klines[symbol][1:]
			}

			s.feed.Publish(kline)
		}
	}
}

func (s *SinaAggregator) extractCloses(symbol string) []float64 {
	klines, ok := s.klines[symbol]
	if !ok || len(klines) == 0 {
		return []float64{}
	}

	closes := make([]float64, len(klines))
	for i, k := range klines {
		closes[i] = k.Close
	}
	return closes
}

func joinSymbols(symbols []string) string {
	result := ""
	for i, s := range symbols {
		if i > 0 {
			result += ","
		}
		result += "s_" + s
	}
	return result
}

func parseSinaQuote(symbol, data string) *Tick {
	prefix := fmt.Sprintf("var hq_str_s_%s=\"", symbol)
	startIdx := -1
	endIdx := -1

	for i := 0; i < len(data)-len(prefix); i++ {
		if data[i:i+len(prefix)] == prefix {
			startIdx = i + len(prefix)
			break
		}
	}

	if startIdx == -1 {
		return nil
	}

	for i := startIdx; i < len(data); i++ {
		if data[i] == '"' {
			endIdx = i
			break
		}
	}

	if endIdx == -1 {
		return nil
	}

	quoteStr := data[startIdx:endIdx]
	parts := splitByComma(quoteStr)
	if len(parts) < 32 {
		return nil
	}

	now := time.Now()
	return &Tick{
		Symbol:    symbol,
		Timestamp: now,
		Open:      parseFloat(parts[1]),
		High:      parseFloat(parts[4]),
		Low:       parseFloat(parts[5]),
		Close:     parseFloat(parts[3]),
		Volume:    parseInt64(parts[8]),
		Amount:    parseFloat(parts[9]),
	}
}

func splitByComma(s string) []string {
	var result []string
	var current []rune

	for _, r := range s {
		if r == ',' {
			result = append(result, string(current))
			current = nil
		} else {
			current = append(current, r)
		}
	}
	if len(current) > 0 {
		result = append(result, string(current))
	}

	return result
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func parseInt64(s string) int64 {
	var i int64
	fmt.Sscanf(s, "%d", &i)
	return i
}
