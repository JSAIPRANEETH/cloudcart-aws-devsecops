package catalog

// Product is the API representation of an item sold by CloudCart.
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
}

// Products returns an immutable demo catalog suitable for a stateless workload.
func Products() []Product {
	return []Product{
		{ID: "cc-100", Name: "Cloud Hoodie", Description: "Soft everyday hoodie for infrastructure builders.", Price: 54.99, Category: "Apparel"},
		{ID: "cc-200", Name: "Deploy Mug", Description: "A ceramic reminder to test before production.", Price: 16.50, Category: "Accessories"},
		{ID: "cc-300", Name: "Platform Notebook", Description: "Document runbooks, incidents, and architecture decisions.", Price: 12.00, Category: "Stationery"},
	}
}

