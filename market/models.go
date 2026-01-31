package market

import "time"

type Tick struct {
	Symbol    string    `json:"symbol"`
	Timestamp time.Time `json:"timestamp"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	Amount    float64   `json:"amount"`
}

type KLine struct {
	Symbol     string             `json:"symbol"`
	Period     string             `json:"period"`
	Timestamp  time.Time          `json:"timestamp"`
	Open       float64            `json:"open"`
	High       float64            `json:"high"`
	Low        float64            `json:"low"`
	Close      float64            `json:"close"`
	Volume     int64              `json:"volume"`
	Indicators map[string]float64 `json:"indicators"`
}

type Indicator struct {
	Symbol      string    `json:"symbol"`
	Period      string    `json:"period"`
	Timestamp   time.Time `json:"timestamp"`
	MA5         float64   `json:"ma5"`
	MA20        float64   `json:"ma20"`
	MA60        float64   `json:"ma60"`
	RSI         float64   `json:"rsi"`
	MACD        float64   `json:"macd"`
	MACDSignal  float64   `json:"macd_signal"`
	MACDHist    float64   `json:"macd_hist"`
	BBUpper     float64   `json:"bb_upper"`
	BBMiddle    float64   `json:"bb_middle"`
	BBLower     float64   `json:"bb_lower"`
}

type MarketSnapshot struct {
	Symbols   []string          `json:"symbols"`
	Ticks     map[string]Tick   `json:"ticks"`
	KLines    map[string][]KLine `json:"klines"`
	Timestamp time.Time         `json:"timestamp"`
}
