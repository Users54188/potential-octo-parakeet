package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"cloudquantbot/llm"
	"cloudquantbot/market"
)

type Server struct {
	aggregator market.Aggregator
	analyzer   *llm.DeepSeekAnalyzer
	feed       *market.Feed
	startTime  time.Time
}

func NewServer(aggregator market.Aggregator, analyzer *llm.DeepSeekAnalyzer, feed *market.Feed) *Server {
	return &Server{
		aggregator: aggregator,
		analyzer:   analyzer,
		feed:       feed,
		startTime:  time.Now(),
	}
}

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	resp := HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
	}

	respondJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleSymbols(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.aggregator.GetSnapshot(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	resp := SymbolsResponse{
		Symbols: snapshot.Symbols,
	}

	respondJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleSnapshot(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.aggregator.GetSnapshot(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	data := make(map[string]Tick)
	for symbol, tick := range snapshot.Ticks {
		change := 0.0
		if tick.Open > 0 {
			change = ((tick.Close - tick.Open) / tick.Open) * 100
		}
		data[symbol] = Tick{
			Price:  tick.Close,
			Change: change,
			Volume: tick.Volume,
		}
	}

	resp := SnapshotResponse{
		Timestamp: snapshot.Timestamp,
		Symbols:   snapshot.Symbols,
		Data:      data,
	}

	respondJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleKLine(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		respondError(w, http.StatusBadRequest, ErrMissingSymbol)
		return
	}

	period := r.URL.Query().Get("period")
	if period == "" {
		period = "1m"
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil && l > 0 {
			limit = l
		}
	}

	snapshot, err := s.aggregator.GetSnapshot(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	klines, ok := snapshot.KLines[symbol]
	if !ok {
		respondError(w, http.StatusNotFound, ErrSymbolNotFound)
		return
	}

	filtered := make([]market.KLine, 0)
	for _, k := range klines {
		if k.Period == period {
			filtered = append(filtered, k)
		}
	}

	if len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}

	respondJSON(w, http.StatusOK, filtered)
}

func (s *Server) HandleIndicators(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		respondError(w, http.StatusBadRequest, ErrMissingSymbol)
		return
	}

	snapshot, err := s.aggregator.GetSnapshot(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	klines, ok := snapshot.KLines[symbol]
	if !ok || len(klines) == 0 {
		respondError(w, http.StatusNotFound, ErrSymbolNotFound)
		return
	}

	latest := klines[len(klines)-1]

	if latest.Indicators == nil {
		respondError(w, http.StatusNotFound, ErrNoIndicators)
		return
	}

	respondJSON(w, http.StatusOK, latest.Indicators)
}

func (s *Server) HandleAnalysis(w http.ResponseWriter, r *http.Request) {
	symbol := r.PathValue("symbol")
	if symbol == "" {
		respondError(w, http.StatusBadRequest, ErrMissingSymbol)
		return
	}

	snapshot, err := s.aggregator.GetSnapshot(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	klines, ok := snapshot.KLines[symbol]
	if !ok || len(klines) == 0 {
		respondError(w, http.StatusNotFound, ErrSymbolNotFound)
		return
	}

	latest := klines[len(klines)-1]

	indicator := &market.Indicator{
		Symbol:    symbol,
		Timestamp: latest.Timestamp,
	}

	if latest.Indicators != nil {
		if v, ok := latest.Indicators["ma5"]; ok {
			indicator.MA5 = v
		}
		if v, ok := latest.Indicators["ma20"]; ok {
			indicator.MA20 = v
		}
		if v, ok := latest.Indicators["ma60"]; ok {
			indicator.MA60 = v
		}
		if v, ok := latest.Indicators["rsi"]; ok {
			indicator.RSI = v
		}
		if v, ok := latest.Indicators["macd"]; ok {
			indicator.MACD = v
		}
		if v, ok := latest.Indicators["macd_signal"]; ok {
			indicator.MACDSignal = v
		}
		if v, ok := latest.Indicators["macd_hist"]; ok {
			indicator.MACDHist = v
		}
		if v, ok := latest.Indicators["bb_upper"]; ok {
			indicator.BBUpper = v
		}
		if v, ok := latest.Indicators["bb_middle"]; ok {
			indicator.BBMiddle = v
		}
		if v, ok := latest.Indicators["bb_lower"]; ok {
			indicator.BBLower = v
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	result, err := s.analyzer.Analyze(ctx, &latest, indicator)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (s *Server) HandleConfigSymbols(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, ErrMethodNotAllowed)
		return
	}

	var req ConfigSymbolsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, ErrInvalidRequest)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "symbols updated",
	})
}

func (s *Server) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.aggregator.GetSnapshot(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err)
		return
	}

	totalKLines := 0
	for _, klines := range snapshot.KLines {
		totalKLines += len(klines)
	}

	resp := MetricsResponse{
		Uptime:        time.Since(s.startTime).Seconds(),
		ActiveSymbols: len(snapshot.Symbols),
		KLinesStored:  totalKLines,
		AnalysesMade:  0,
	}

	respondJSON(w, http.StatusOK, resp)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, err error) {
	respondJSON(w, status, map[string]string{
		"error": err.Error(),
	})
}

type APIError struct {
	Message string `json:"message"`
}

func (e APIError) Error() string {
	return e.Message
}

var (
	ErrMissingSymbol   = APIError{Message: "symbol is required"}
	ErrSymbolNotFound  = APIError{Message: "symbol not found"}
	ErrNoIndicators    = APIError{Message: "no indicators available"}
	ErrMethodNotAllowed = APIError{Message: "method not allowed"}
	ErrInvalidRequest   = APIError{Message: "invalid request"}
)
