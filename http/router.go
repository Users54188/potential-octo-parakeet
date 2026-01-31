package http

import (
	"context"
	"net/http"
	"time"
)

func NewRouter(server *Server, timeout time.Duration) *http.ServeMux {
	mux := http.NewServeMux()

	h := http.TimeoutHandler(server, timeout, "request timeout")

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		server.HandleHealth(w, r)
	})

	mux.HandleFunc("GET /api/symbols", func(w http.ResponseWriter, r *http.Request) {
		server.HandleSymbols(w, r)
	})

	mux.HandleFunc("GET /api/snapshot", func(w http.ResponseWriter, r *http.Request) {
		server.HandleSnapshot(w, r)
	})

	mux.HandleFunc("GET /api/kline/{symbol}", func(w http.ResponseWriter, r *http.Request) {
		server.HandleKLine(w, r)
	})

	mux.HandleFunc("GET /api/indicators/{symbol}", func(w http.ResponseWriter, r *http.Request) {
		server.HandleIndicators(w, r)
	})

	mux.HandleFunc("GET /api/analysis/{symbol}", func(w http.ResponseWriter, r *http.Request) {
		server.HandleAnalysis(w, r)
	})

	mux.HandleFunc("POST /api/config/symbols", func(w http.ResponseWriter, r *http.Request) {
		server.HandleConfigSymbols(w, r)
	})

	mux.HandleFunc("GET /api/metrics", func(w http.ResponseWriter, r *http.Request) {
		server.HandleMetrics(w, r)
	})

	return mux
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	select {
	case <-ctx.Done():
		http.Error(w, "request cancelled", http.StatusRequestTimeout)
		return
	default:
	}
}

func StartHTTPServer(addr string, server *Server, timeout time.Duration) (*http.Server, error) {
	router := NewRouter(server, timeout)

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  timeout,
		WriteTimeout: timeout,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	return httpServer, nil
}

func ShutdownHTTPServer(server *http.Server, ctx context.Context) error {
	return server.Shutdown(ctx)
}
