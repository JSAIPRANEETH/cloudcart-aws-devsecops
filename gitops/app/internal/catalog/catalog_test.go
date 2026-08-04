package catalog

import "testing"

func TestProductsHaveRequiredFields(t *testing.T) {
	products := Products()
	if len(products) == 0 {
		t.Fatal("expected at least one product")
	}

	seen := make(map[string]bool, len(products))
	for _, product := range products {
		if product.ID == "" || product.Name == "" || product.PriceCents <= 0 {
			t.Fatalf("invalid product: %+v", product)
		}
		if seen[product.ID] {
			t.Fatalf("duplicate product ID: %s", product.ID)
		}
		seen[product.ID] = true
	}
}

func TestByID(t *testing.T) {
	product, ok := ByID("cc-400")
	if !ok || product.Name != "SRE Desk Mat" {
		t.Fatalf("unexpected lookup result: %+v, %v", product, ok)
	}
	if _, ok := ByID("missing"); ok {
		t.Fatal("expected missing product lookup to fail")
	}
}
