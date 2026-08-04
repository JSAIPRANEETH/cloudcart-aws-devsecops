package checkout

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"cloudcart.dev/app/internal/catalog"
)

const (
	freeShippingThreshold int64 = 7500
	standardShipping      int64 = 799
	taxBasisPoints        int64 = 825
)

type Customer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type Request struct {
	Customer Customer      `json:"customer"`
	Items    []ItemRequest `json:"items"`
}

type LineItem struct {
	ProductID      string `json:"product_id"`
	Name           string `json:"name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	TotalCents     int64  `json:"total_cents"`
}

type Order struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	Customer      Customer   `json:"customer"`
	Items         []LineItem `json:"items"`
	SubtotalCents int64      `json:"subtotal_cents"`
	ShippingCents int64      `json:"shipping_cents"`
	TaxCents      int64      `json:"tax_cents"`
	TotalCents    int64      `json:"total_cents"`
	CreatedAt     time.Time  `json:"created_at"`
	Message       string     `json:"message"`
}

// Create validates a demo checkout and calculates its server-authoritative totals.
// Orders are intentionally not persisted; the endpoint demonstrates API behavior only.
func Create(request Request, now time.Time) (Order, error) {
	request.Customer.Name = strings.TrimSpace(request.Customer.Name)
	request.Customer.Email = strings.TrimSpace(request.Customer.Email)

	if len(request.Customer.Name) < 2 || len(request.Customer.Name) > 80 {
		return Order{}, errors.New("name must be between 2 and 80 characters")
	}
	address, err := mail.ParseAddress(request.Customer.Email)
	if err != nil || address.Address != request.Customer.Email || len(request.Customer.Email) > 120 {
		return Order{}, errors.New("enter a valid email address")
	}
	if len(request.Items) == 0 || len(request.Items) > 20 {
		return Order{}, errors.New("order must contain between 1 and 20 products")
	}

	seen := make(map[string]bool, len(request.Items))
	lines := make([]LineItem, 0, len(request.Items))
	var subtotal int64

	for _, item := range request.Items {
		if seen[item.ProductID] {
			return Order{}, fmt.Errorf("product %q appears more than once", item.ProductID)
		}
		seen[item.ProductID] = true

		product, ok := catalog.ByID(item.ProductID)
		if !ok {
			return Order{}, fmt.Errorf("product %q was not found", item.ProductID)
		}
		if item.Quantity < 1 || item.Quantity > 10 || item.Quantity > product.Inventory {
			return Order{}, fmt.Errorf("invalid quantity for %s", product.Name)
		}

		lineTotal := product.PriceCents * int64(item.Quantity)
		subtotal += lineTotal
		lines = append(lines, LineItem{
			ProductID:      product.ID,
			Name:           product.Name,
			Quantity:       item.Quantity,
			UnitPriceCents: product.PriceCents,
			TotalCents:     lineTotal,
		})
	}

	shipping := standardShipping
	if subtotal >= freeShippingThreshold {
		shipping = 0
	}
	tax := (subtotal*taxBasisPoints + 5000) / 10000

	return Order{
		ID:            newOrderID(now),
		Status:        "confirmed",
		Customer:      request.Customer,
		Items:         lines,
		SubtotalCents: subtotal,
		ShippingCents: shipping,
		TaxCents:      tax,
		TotalCents:    subtotal + shipping + tax,
		CreatedAt:     now.UTC(),
		Message:       "Demo order confirmed. No payment was collected.",
	}, nil
}

func newOrderID(now time.Time) string {
	randomBytes := make([]byte, 3)
	if _, err := rand.Read(randomBytes); err != nil {
		return fmt.Sprintf("CC-%s-%06d", now.UTC().Format("060102"), now.UnixNano()%1000000)
	}
	return fmt.Sprintf("CC-%s-%s", now.UTC().Format("060102"), strings.ToUpper(hex.EncodeToString(randomBytes)))
}
