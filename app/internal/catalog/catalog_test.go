package catalog

import "testing"

func TestProductsHaveRequiredFields(t *testing.T) {
	products := Products()
	if len(products) == 0 {
		t.Fatal("expected at least one product")
	}

	seen := make(map[string]bool, len(products))
	for _, product := range products {
		if product.ID == "" || product.Name == "" || product.Price <= 0 {
			t.Fatalf("invalid product: %+v", product)
		}
		if seen[product.ID] {
			t.Fatalf("duplicate product ID: %s", product.ID)
		}
		seen[product.ID] = true
	}
}

