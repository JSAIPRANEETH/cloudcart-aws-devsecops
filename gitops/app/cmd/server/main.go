package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"cloudcart.dev/app/internal/catalog"
	"cloudcart.dev/app/internal/checkout"
)

//go:embed static/*
var staticFiles embed.FS

var (
	requests   atomic.Uint64
	orders     atomic.Uint64
	appStarted = time.Now()
	appVersion = envOrDefault("APP_VERSION", "v2-dev")
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	mux := http.NewServeMux()

	assets, err := fs.Sub(staticFiles, "static")
	if err != nil {
		logger.Error("load static files", "error", err)
		os.Exit(1)
	}

	mux.Handle("GET /", http.FileServer(http.FS(assets)))
	mux.HandleFunc("GET /api/products", productsHandler)
	mux.HandleFunc("GET /api/categories", categoriesHandler)
	mux.HandleFunc("GET /api/stats", statsHandler)
	mux.HandleFunc("POST /api/orders", orderHandler)
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /readyz", healthHandler)
	mux.HandleFunc("GET /metrics", metricsHandler)

	handler := securityHeaders(requestLogger(logger, mux))
	port := envOrDefault("PORT", "8080")
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server started", "port", port, "version", appVersion)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownSignal

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped")
}

func productsHandler(w http.ResponseWriter, _ *http.Request) {
	products := catalog.Products()
	writeJSON(w, http.StatusOK, map[string]any{
		"products": products,
		"count":    len(products),
		"version":  appVersion,
	})
}

func categoriesHandler(w http.ResponseWriter, _ *http.Request) {
	unique := make(map[string]bool)
	for _, product := range catalog.Products() {
		unique[product.Category] = true
	}
	categories := make([]string, 0, len(unique))
	for category := range unique {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	writeJSON(w, http.StatusOK, map[string]any{"categories": categories})
}

func statsHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version":        appVersion,
		"uptime_seconds": int64(time.Since(appStarted).Seconds()),
		"requests":       requests.Load(),
		"demo_orders":    orders.Load(),
		"region":         envOrDefault("AWS_REGION", "local"),
	})
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()

	var request checkout.Request
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be valid order JSON")
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}

	order, err := checkout.Create(request, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	orders.Add(1)
	writeJSON(w, http.StatusCreated, map[string]any{"order": order})
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func metricsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, `# HELP cloudcart_http_requests_total Total HTTP requests.
# TYPE cloudcart_http_requests_total counter
cloudcart_http_requests_total %d
# HELP cloudcart_demo_orders_total Successfully confirmed demo orders.
# TYPE cloudcart_demo_orders_total counter
cloudcart_demo_orders_total %d
# HELP cloudcart_uptime_seconds Process uptime in seconds.
# TYPE cloudcart_uptime_seconds gauge
cloudcart_uptime_seconds %.0f
`, requests.Load(), orders.Load(), time.Since(appStarted).Seconds())
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("encode response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func requestLogger(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		requests.Add(1)
		next.ServeHTTP(w, r)
		logger.Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
	})
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func init() {
	if value := os.Getenv("PORT"); value != "" {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			panic("PORT must be a number between 1 and 65535")
		}
	}
}
