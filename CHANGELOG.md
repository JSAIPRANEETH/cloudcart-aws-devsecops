# Changelog

## 2.0.0 - 2026-08-04

### Storefront

- Rebuilt the interface as a responsive mobile and desktop storefront.
- Expanded the catalog from three to eight products and added categories, ratings, stock, badges, and features.
- Added live search, category filters, price/rating sorting, and useful empty states.
- Added a browser-persistent cart with quantity controls, inventory limits, removal, totals, and free-shipping progress.
- Added light and dark themes, keyboard search, reduced-motion support, semantic controls, and clearer focus states.
- Added installable web-app metadata and HTTPS-only service-worker registration for static asset caching.

### API and reliability

- Added `/api/categories`, `/api/stats`, and `POST /api/orders`.
- Added strict server-side customer/item validation and authoritative subtotal, shipping, tax, and total calculations.
- Added generated demo order references without payment collection or order persistence.
- Expanded Prometheus metrics with uptime and successful demo-order counters.
- Added a restrictive Content Security Policy and additional browser security headers.
- Added unit coverage for catalog lookup, checkout calculation, invalid orders, categories, and security headers.

### Operations

- Added an EC2 V2 upgrade guide with health verification and a recoverable V1 rollback path.
- Updated application version values in the Go service and Kubernetes overlays.
