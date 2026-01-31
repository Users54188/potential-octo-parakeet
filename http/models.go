package http

import "time"

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

type SymbolsResponse struct {
	Symbols []string `json:"symbols"`
}

type KLineRequest struct {
	Period string `json:"period"`
	Limit  int    `json:"limit"`
}

type SnapshotResponse struct {
	Timestamp time.Time       `json:"timestamp"`
	Symbols   []string        `json:"symbols"`
	Data      map[string]Tick `json:"data"`
}

type Tick struct {
	Price  float64 `json:"price"`
	Change float64 `json:"change"`
	Volume int64   `json:"volume"`
}

type AnalysisRequest struct {
	Symbol string `json:"symbol"`
	Period string `json:"period"`
}

type ConfigSymbolsRequest struct {
	Action  string   `json:"action"`
	Symbols []string `json:"symbols"`
}

type MetricsResponse struct {
	Uptime        float64 `json:"uptime"`
	ActiveSymbols int     `json:"active_symbols"`
	KLinesStored  int     `json:"klines_stored"`
	AnalysesMade  int     `json:"analyses_made"`
}
