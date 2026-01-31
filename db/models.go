package db

import (
	"database/sql"
	"time"
)

type KLineDB struct {
	ID        int64     `json:"id"`
	Symbol    string    `json:"symbol"`
	Period    string    `json:"period"`
	Timestamp time.Time `json:"timestamp"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	CreatedAt time.Time `json:"created_at"`
}

type IndicatorDB struct {
	ID         int64     `json:"id"`
	Symbol     string    `json:"symbol"`
	Period     string    `json:"period"`
	Timestamp  time.Time `json:"timestamp"`
	MA5        *float64  `json:"ma5"`
	MA20       *float64  `json:"ma20"`
	MA60       *float64  `json:"ma60"`
	RSI        *float64  `json:"rsi"`
	MACD       *float64  `json:"macd"`
	MACDSignal *float64  `json:"macd_signal"`
	MACDHist   *float64  `json:"macd_hist"`
	BBUpper    *float64  `json:"bb_upper"`
	BBMiddle   *float64  `json:"bb_middle"`
	BBLower    *float64  `json:"bb_lower"`
	CreatedAt  time.Time `json:"created_at"`
}

type Trade struct {
	ID        int64     `json:"id"`
	Symbol    string    `json:"symbol"`
	Side      string    `json:"side"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	Amount    float64   `json:"amount"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
}

type ConfigDB struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AnalysisDB struct {
	ID        int64     `json:"id"`
	Symbol    string    `json:"symbol"`
	Timestamp time.Time `json:"timestamp"`
	Trend     string    `json:"trend"`
	Risk      string    `json:"risk"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func float64Ptr(f float64) *float64 {
	return &f
}

func ptrToFloat64(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}
