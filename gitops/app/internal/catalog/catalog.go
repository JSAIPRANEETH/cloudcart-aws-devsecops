package catalog

// Product is the API representation of an item sold by CloudCart.
type Product struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	PriceCents  int64    `json:"price_cents"`
	Category    string   `json:"category"`
	Icon        string   `json:"icon"`
	Badge       string   `json:"badge,omitempty"`
	Rating      float64  `json:"rating"`
	Inventory   int      `json:"inventory"`
	Features    []string `json:"features"`
}

// Products returns an immutable demo catalog suitable for a stateless workload.
func Products() []Product {
	return []Product{
		{ID: "cc-100", Name: "Cloud Hoodie", Description: "A heavyweight everyday layer for late-night releases and cool data centers.", PriceCents: 5499, Category: "Apparel", Icon: "☁️", Badge: "Popular", Rating: 4.9, Inventory: 18, Features: []string{"Organic cotton", "Relaxed fit"}},
		{ID: "cc-200", Name: "Deploy Mug", Description: "A ceramic reminder to test, observe, and then ship with confidence.", PriceCents: 1650, Category: "Workspace", Icon: "☕", Rating: 4.7, Inventory: 32, Features: []string{"Dishwasher safe", "12 oz"}},
		{ID: "cc-300", Name: "Platform Notebook", Description: "Capture runbooks, incident notes, and architecture decisions in one place.", PriceCents: 1200, Category: "Stationery", Icon: "📓", Badge: "New", Rating: 4.8, Inventory: 24, Features: []string{"Dot grid", "Lay-flat binding"}},
		{ID: "cc-400", Name: "SRE Desk Mat", Description: "A generous work surface printed with a practical incident-response checklist.", PriceCents: 2899, Category: "Workspace", Icon: "🖥️", Rating: 4.9, Inventory: 14, Features: []string{"Non-slip base", "Water resistant"}},
		{ID: "cc-500", Name: "Kubernetes Cap", Description: "A clean six-panel cap for cluster operators and platform engineers.", PriceCents: 2499, Category: "Apparel", Icon: "🧢", Rating: 4.6, Inventory: 21, Features: []string{"Adjustable fit", "Embroidered mark"}},
		{ID: "cc-600", Name: "Incident Cards", Description: "Pocket-sized prompts for triage, communication, mitigation, and review.", PriceCents: 1899, Category: "Learning", Icon: "🃏", Badge: "Team pick", Rating: 5.0, Inventory: 40, Features: []string{"36 prompts", "Reusable case"}},
		{ID: "cc-700", Name: "Cable Organizer", Description: "Keep charging, console, and networking cables labeled and under control.", PriceCents: 999, Category: "Accessories", Icon: "🔌", Rating: 4.5, Inventory: 45, Features: []string{"Six reusable ties", "Writable labels"}},
		{ID: "cc-800", Name: "Cloud Architect Tote", Description: "A durable carryall sized for a laptop, notebook, and daily essentials.", PriceCents: 2199, Category: "Accessories", Icon: "👜", Rating: 4.7, Inventory: 16, Features: []string{"Recycled canvas", "Inside pocket"}},
	}
}

// ByID returns a product and whether it exists in the current catalog.
func ByID(id string) (Product, bool) {
	for _, product := range Products() {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}
