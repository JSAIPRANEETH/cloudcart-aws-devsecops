package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	healthHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.Code)
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("expected JSON content type, got %q", response.Header().Get("Content-Type"))
	}
}

func TestProductsHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/products", nil)
	response := httptest.NewRecorder()

	productsHandler(response, request)

	var payload struct {
		Products []map[string]any `json:"products"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode product response: %v", err)
	}
	if len(payload.Products) != 3 {
		t.Fatalf("expected three products, got %d", len(payload.Products))
	}
}

func TestMetricsHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response := httptest.NewRecorder()

	metricsHandler(response, request)

	if !strings.Contains(response.Body.String(), "cloudcart_http_requests_total") {
		t.Fatal("expected request counter in Prometheus response")
	}
}

