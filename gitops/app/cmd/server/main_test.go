package main

import (
	"bytes"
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
	if len(payload.Products) != 8 {
		t.Fatalf("expected eight products, got %d", len(payload.Products))
	}
}

func TestCategoriesHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/categories", nil)
	response := httptest.NewRecorder()

	categoriesHandler(response, request)

	var payload struct {
		Categories []string `json:"categories"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode category response: %v", err)
	}
	if len(payload.Categories) != 5 {
		t.Fatalf("expected five categories, got %d", len(payload.Categories))
	}
	if payload.Categories[0] != "Accessories" {
		t.Fatalf("expected sorted categories, got first category %q", payload.Categories[0])
	}
}

func TestOrderHandler(t *testing.T) {
	body := []byte(`{"customer":{"name":"Sai Praneeth","email":"sai@example.com"},"items":[{"product_id":"cc-100","quantity":1}]}`)
	request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(body))
	response := httptest.NewRecorder()

	orderHandler(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", response.Code, response.Body.String())
	}
	var payload struct {
		Order struct {
			ID         string `json:"id"`
			TotalCents int64  `json:"total_cents"`
		} `json:"order"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode order response: %v", err)
	}
	if payload.Order.ID == "" || payload.Order.TotalCents != 6752 {
		t.Fatalf("unexpected order response: %#v", payload.Order)
	}
}

func TestOrderHandlerRejectsUnknownProduct(t *testing.T) {
	body := []byte(`{"customer":{"name":"Sai Praneeth","email":"sai@example.com"},"items":[{"product_id":"missing","quantity":1}]}`)
	request := httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewReader(body))
	response := httptest.NewRecorder()

	orderHandler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
	if !strings.Contains(response.Body.String(), "was not found") {
		t.Fatalf("expected useful validation error, got %s", response.Body.String())
	}
}

func TestSecurityHeaders(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()
	handler := securityHeaders(http.HandlerFunc(healthHandler))

	handler.ServeHTTP(response, request)

	if response.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("expected nosniff security header")
	}
	if !strings.Contains(response.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatal("expected a restrictive content security policy")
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
