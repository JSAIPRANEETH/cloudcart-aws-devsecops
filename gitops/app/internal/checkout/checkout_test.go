package checkout

import (
	"strings"
	"testing"
	"time"
)

func TestCreateCalculatesOrder(t *testing.T) {
	request := Request{
		Customer: Customer{Name: "Sai Praneeth", Email: "sai@example.com"},
		Items: []ItemRequest{
			{ProductID: "cc-100", Quantity: 1},
			{ProductID: "cc-200", Quantity: 2},
		},
	}

	order, err := Create(request, time.Date(2026, time.August, 4, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.SubtotalCents != 8799 {
		t.Fatalf("expected subtotal 8799, got %d", order.SubtotalCents)
	}
	if order.ShippingCents != 0 {
		t.Fatalf("expected free shipping, got %d", order.ShippingCents)
	}
	if order.TotalCents <= order.SubtotalCents {
		t.Fatal("expected tax to be included in total")
	}
	if !strings.HasPrefix(order.ID, "CC-260804-") {
		t.Fatalf("unexpected order ID: %s", order.ID)
	}
}

func TestCreateRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name    string
		request Request
	}{
		{name: "missing customer", request: Request{Items: []ItemRequest{{ProductID: "cc-100", Quantity: 1}}}},
		{name: "invalid email", request: Request{Customer: Customer{Name: "Sai", Email: "invalid"}, Items: []ItemRequest{{ProductID: "cc-100", Quantity: 1}}}},
		{name: "unknown product", request: Request{Customer: Customer{Name: "Sai", Email: "sai@example.com"}, Items: []ItemRequest{{ProductID: "missing", Quantity: 1}}}},
		{name: "invalid quantity", request: Request{Customer: Customer{Name: "Sai", Email: "sai@example.com"}, Items: []ItemRequest{{ProductID: "cc-100", Quantity: 99}}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Create(test.request, time.Now()); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
