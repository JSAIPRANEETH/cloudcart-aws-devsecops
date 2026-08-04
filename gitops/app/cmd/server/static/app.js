"use strict";

const FREE_SHIPPING_CENTS = 7500;
const STANDARD_SHIPPING_CENTS = 799;
const TAX_RATE = 0.0825;
const CART_KEY = "cloudcart-cart-v2";
const THEME_KEY = "cloudcart-theme";

const state = {
  products: [],
  categories: [],
  cart: loadCart(),
  query: "",
  category: "All",
  sort: "featured",
};

const elements = {
  cartCount: document.querySelector("#cartCount"),
  cartDrawer: document.querySelector("#cartDrawer"),
  cartEmpty: document.querySelector("#cartEmpty"),
  cartItems: document.querySelector("#cartItems"),
  cartShipping: document.querySelector("#cartShipping"),
  cartSubtotal: document.querySelector("#cartSubtotal"),
  cartSummary: document.querySelector("#cartSummary"),
  cartTax: document.querySelector("#cartTax"),
  cartTotal: document.querySelector("#cartTotal"),
  categoryList: document.querySelector("#categoryList"),
  checkoutDialog: document.querySelector("#checkoutDialog"),
  checkoutError: document.querySelector("#checkoutError"),
  checkoutForm: document.querySelector("#checkoutForm"),
  checkoutTotal: document.querySelector("#checkoutTotal"),
  drawerBackdrop: document.querySelector("#drawerBackdrop"),
  emptyState: document.querySelector("#emptyState"),
  openCart: document.querySelector("#openCart"),
  productGrid: document.querySelector("#productGrid"),
  resultCount: document.querySelector("#resultCount"),
  searchInput: document.querySelector("#searchInput"),
  serviceStatus: document.querySelector("#serviceStatus"),
  shippingBar: document.querySelector("#shippingBar"),
  shippingMessage: document.querySelector("#shippingMessage"),
  sortSelect: document.querySelector("#sortSelect"),
  submitOrder: document.querySelector("#submitOrder"),
  successDialog: document.querySelector("#successDialog"),
  themeToggle: document.querySelector("#themeToggle"),
  toast: document.querySelector("#toast"),
};

function loadCart() {
  try {
    const saved = JSON.parse(localStorage.getItem(CART_KEY) || "{}");
    if (!saved || typeof saved !== "object" || Array.isArray(saved)) {
      return {};
    }

    return Object.fromEntries(
      Object.entries(saved)
        .filter(
          ([id, quantity]) =>
            typeof id === "string" &&
            Number.isInteger(quantity) &&
            quantity > 0,
        )
        .map(([id, quantity]) => [id, Math.min(quantity, 10)]),
    );
  } catch {
    return {};
  }
}

function saveCart() {
  localStorage.setItem(CART_KEY, JSON.stringify(state.cart));
}

function formatMoney(cents) {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
  }).format(cents / 100);
}

function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

function filteredProducts() {
  const query = state.query.trim().toLowerCase();
  const filtered = state.products.filter((product) => {
    const categoryMatch =
      state.category === "All" || product.category === state.category;
    const searchText = [
      product.name,
      product.description,
      product.category,
      ...product.features,
    ]
      .join(" ")
      .toLowerCase();
    return categoryMatch && (!query || searchText.includes(query));
  });

  return filtered.sort((left, right) => {
    if (state.sort === "price-asc") return left.price_cents - right.price_cents;
    if (state.sort === "price-desc")
      return right.price_cents - left.price_cents;
    if (state.sort === "rating") return right.rating - left.rating;
    return state.products.indexOf(left) - state.products.indexOf(right);
  });
}

function renderProducts() {
  const products = filteredProducts();
  elements.resultCount.textContent = String(products.length);
  elements.emptyState.hidden = products.length !== 0;
  elements.productGrid.hidden = products.length === 0;
  elements.productGrid.setAttribute("aria-busy", "false");

  elements.productGrid.innerHTML = products
    .map(
      (product) => `
        <article class="product-card">
          <div class="product-art">
            ${product.badge ? `<span class="product-badge">${escapeHTML(product.badge)}</span>` : ""}
            <span class="product-icon" aria-hidden="true">${escapeHTML(product.icon)}</span>
          </div>
          <div class="product-body">
            <div class="product-meta">
              <span>${escapeHTML(product.category)}</span>
              <span class="rating" aria-label="Rated ${product.rating} out of 5">★ ${product.rating.toFixed(1)}</span>
            </div>
            <h3>${escapeHTML(product.name)}</h3>
            <p class="product-description">${escapeHTML(product.description)}</p>
            <ul class="product-features">
              ${product.features.map((feature) => `<li>${escapeHTML(feature)}</li>`).join("")}
            </ul>
            <div class="product-footer">
              <div><span class="price">${formatMoney(product.price_cents)}</span><span class="stock"> · ${product.inventory} available</span></div>
              <button class="add-button" type="button" data-add-product="${escapeHTML(product.id)}" aria-label="Add ${escapeHTML(product.name)} to cart">Add +</button>
            </div>
          </div>
        </article>`,
    )
    .join("");
}

function renderCategories() {
  const categories = ["All", ...state.categories];
  elements.categoryList.innerHTML = categories
    .map(
      (category) =>
        `<button class="category-chip${state.category === category ? " is-active" : ""}" type="button" data-category="${escapeHTML(category)}" aria-pressed="${state.category === category}">${escapeHTML(category)}</button>`,
    )
    .join("");
}

function cartLines() {
  return Object.entries(state.cart)
    .map(([id, quantity]) => {
      const product = state.products.find((item) => item.id === id);
      if (!product) return null;
      return { product, quantity: Math.min(quantity, product.inventory, 10) };
    })
    .filter(Boolean);
}

function calculateTotals(lines = cartLines()) {
  const subtotal = lines.reduce(
    (sum, line) => sum + line.product.price_cents * line.quantity,
    0,
  );
  const shipping =
    subtotal >= FREE_SHIPPING_CENTS || subtotal === 0
      ? 0
      : STANDARD_SHIPPING_CENTS;
  const tax = Math.round(subtotal * TAX_RATE);
  return { subtotal, shipping, tax, total: subtotal + shipping + tax };
}

function renderCart() {
  const lines = cartLines();
  const itemCount = lines.reduce((sum, line) => sum + line.quantity, 0);
  const totals = calculateTotals(lines);

  elements.cartCount.textContent = String(itemCount);
  elements.openCart.setAttribute(
    "aria-label",
    `Shopping bag, ${itemCount} ${itemCount === 1 ? "item" : "items"}`,
  );
  elements.cartEmpty.hidden = lines.length !== 0;
  elements.cartSummary.hidden = lines.length === 0;

  elements.cartItems.innerHTML = lines
    .map(
      ({ product, quantity }) => `
        <article class="cart-line">
          <div class="cart-line-icon" aria-hidden="true">${escapeHTML(product.icon)}</div>
          <div class="cart-line-info">
            <div class="cart-line-head"><strong>${escapeHTML(product.name)}</strong><span>${formatMoney(product.price_cents * quantity)}</span></div>
            <div class="cart-line-actions">
              <div class="quantity-control" aria-label="Quantity for ${escapeHTML(product.name)}">
                <button type="button" data-quantity="decrease" data-product-id="${escapeHTML(product.id)}" aria-label="Decrease quantity">−</button>
                <span>${quantity}</span>
                <button type="button" data-quantity="increase" data-product-id="${escapeHTML(product.id)}" aria-label="Increase quantity">+</button>
              </div>
              <button class="remove-button" type="button" data-remove-product="${escapeHTML(product.id)}">Remove</button>
            </div>
          </div>
        </article>`,
    )
    .join("");

  elements.cartSubtotal.textContent = formatMoney(totals.subtotal);
  elements.cartShipping.textContent =
    totals.shipping === 0 && totals.subtotal > 0
      ? "Free"
      : formatMoney(totals.shipping);
  elements.cartTax.textContent = formatMoney(totals.tax);
  elements.cartTotal.textContent = formatMoney(totals.total);
  elements.checkoutTotal.textContent = formatMoney(totals.total);

  const remaining = Math.max(FREE_SHIPPING_CENTS - totals.subtotal, 0);
  elements.shippingBar.value = Math.min(totals.subtotal, FREE_SHIPPING_CENTS);
  if (totals.subtotal === 0) {
    elements.shippingMessage.textContent = "Add products to start your cart.";
  } else if (remaining > 0) {
    elements.shippingMessage.textContent = `Add ${formatMoney(remaining)} more for free shipping.`;
  } else {
    elements.shippingMessage.textContent = "Free shipping unlocked.";
  }
}

function addProduct(productID) {
  const product = state.products.find((item) => item.id === productID);
  if (!product) return;

  const currentQuantity = state.cart[productID] || 0;
  if (currentQuantity >= Math.min(product.inventory, 10)) {
    showToast(`Maximum quantity reached for ${product.name}.`);
    return;
  }

  state.cart[productID] = currentQuantity + 1;
  saveCart();
  renderCart();
  showToast(`${product.name} added to your bag.`);
}

function updateQuantity(productID, change) {
  const product = state.products.find((item) => item.id === productID);
  if (!product || !state.cart[productID]) return;

  const nextQuantity = state.cart[productID] + change;
  if (nextQuantity <= 0) {
    delete state.cart[productID];
  } else if (nextQuantity <= Math.min(product.inventory, 10)) {
    state.cart[productID] = nextQuantity;
  } else {
    showToast(`Only ${Math.min(product.inventory, 10)} allowed in this demo.`);
  }
  saveCart();
  renderCart();
}

function removeProduct(productID) {
  delete state.cart[productID];
  saveCart();
  renderCart();
}

function openCart() {
  document.body.classList.add("drawer-open");
  elements.drawerBackdrop.hidden = false;
  elements.cartDrawer.classList.add("is-open");
  elements.cartDrawer.inert = false;
  elements.openCart.setAttribute("aria-expanded", "true");
  document.querySelector("#closeCart").focus();
}

function closeCart({ returnFocus = true } = {}) {
  document.body.classList.remove("drawer-open");
  elements.cartDrawer.classList.remove("is-open");
  elements.cartDrawer.inert = true;
  elements.openCart.setAttribute("aria-expanded", "false");
  window.setTimeout(() => {
    elements.drawerBackdrop.hidden = true;
  }, 220);
  if (returnFocus) elements.openCart.focus();
}

let toastTimer;
function showToast(message) {
  window.clearTimeout(toastTimer);
  elements.toast.textContent = message;
  elements.toast.classList.add("is-visible");
  toastTimer = window.setTimeout(
    () => elements.toast.classList.remove("is-visible"),
    2600,
  );
}

function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  localStorage.setItem(THEME_KEY, theme);
  const light = theme === "light";
  elements.themeToggle.querySelector(".theme-icon").textContent = light
    ? "☾"
    : "☀";
  elements.themeToggle.setAttribute(
    "aria-label",
    `Switch to ${light ? "dark" : "light"} theme`,
  );
  document
    .querySelector('meta[name="theme-color"]')
    .setAttribute("content", light ? "#f5f7fb" : "#07111f");
}

function initializeTheme() {
  const saved = localStorage.getItem(THEME_KEY);
  const preferred = window.matchMedia("(prefers-color-scheme: light)").matches
    ? "light"
    : "dark";
  setTheme(saved === "light" || saved === "dark" ? saved : preferred);
}

function formatUptime(seconds) {
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ${seconds % 60}s`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ${minutes % 60}m`;
  return `${Math.floor(hours / 24)}d ${hours % 24}h`;
}

async function refreshStats() {
  const statusText = elements.serviceStatus.querySelector(".status-text");
  try {
    const [healthResponse, statsResponse] = await Promise.all([
      fetch("/healthz", { headers: { Accept: "application/json" } }),
      fetch("/api/stats", { headers: { Accept: "application/json" } }),
    ]);
    if (!healthResponse.ok || !statsResponse.ok)
      throw new Error("Service unavailable");

    const [health, stats] = await Promise.all([
      healthResponse.json(),
      statsResponse.json(),
    ]);
    const healthy = health.status === "ok";
    elements.serviceStatus.className = `service-status ${healthy ? "is-healthy" : "is-error"}`;
    statusText.textContent = healthy
      ? "Service healthy"
      : "Service unavailable";
    document.querySelector("#statHealth").innerHTML =
      `<i class="pulse ${healthy ? "is-healthy" : ""}"></i> ${healthy ? "Healthy" : "Unavailable"}`;
    document.querySelector("#statVersion").textContent = stats.version;
    document.querySelector("#statRegion").textContent = stats.region;
    document.querySelector("#statUptime").textContent = formatUptime(
      stats.uptime_seconds,
    );
    document.querySelector("#statRequests").textContent = Number(
      stats.requests,
    ).toLocaleString();
    document.querySelector("#statOrders").textContent = Number(
      stats.demo_orders,
    ).toLocaleString();
    document.querySelector("#heroVersion").textContent = stats.version;
    document.querySelector("#heroRegion").textContent = stats.region;
    document.querySelector("#heroRequests").textContent = Number(
      stats.requests,
    ).toLocaleString();
  } catch {
    elements.serviceStatus.className = "service-status is-error";
    statusText.textContent = "Service unavailable";
    document.querySelector("#statHealth").innerHTML =
      '<i class="pulse"></i> Unavailable';
  }
}

async function loadCatalog() {
  try {
    const [productsResponse, categoriesResponse] = await Promise.all([
      fetch("/api/products", { headers: { Accept: "application/json" } }),
      fetch("/api/categories", { headers: { Accept: "application/json" } }),
    ]);
    if (!productsResponse.ok || !categoriesResponse.ok)
      throw new Error("Catalog unavailable");

    const [catalog, categoryData] = await Promise.all([
      productsResponse.json(),
      categoriesResponse.json(),
    ]);
    state.products = Array.isArray(catalog.products) ? catalog.products : [];
    state.categories = Array.isArray(categoryData.categories)
      ? categoryData.categories
      : [];

    const validProductIDs = new Set(
      state.products.map((product) => product.id),
    );
    state.cart = Object.fromEntries(
      Object.entries(state.cart).filter(([id]) => validProductIDs.has(id)),
    );
    saveCart();
    renderCategories();
    renderProducts();
    renderCart();
  } catch {
    elements.productGrid.setAttribute("aria-busy", "false");
    elements.productGrid.innerHTML =
      '<div class="empty-state"><h3>Catalog unavailable</h3><p>Refresh the page after the API is reachable.</p></div>';
    showToast("Could not load the catalog.");
  }
}

async function submitOrder(event) {
  event.preventDefault();
  if (!elements.checkoutForm.reportValidity()) return;

  const lines = cartLines();
  if (lines.length === 0) {
    elements.checkoutDialog.close();
    showToast("Your bag is empty.");
    return;
  }

  const formData = new FormData(elements.checkoutForm);
  const payload = {
    customer: {
      name: String(formData.get("name") || "").trim(),
      email: String(formData.get("email") || "").trim(),
    },
    items: lines.map(({ product, quantity }) => ({
      product_id: product.id,
      quantity,
    })),
  };

  elements.checkoutError.hidden = true;
  elements.submitOrder.disabled = true;
  elements.submitOrder.textContent = "Confirming…";

  try {
    const response = await fetch("/api/orders", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify(payload),
    });
    const result = await response.json();
    if (!response.ok)
      throw new Error(result.error || "Order could not be confirmed");

    const order = result.order;
    state.cart = {};
    saveCart();
    renderCart();
    elements.checkoutForm.reset();
    elements.checkoutDialog.close();
    closeCart({ returnFocus: false });
    document.querySelector("#orderReference").textContent = order.id;
    document.querySelector("#successMessage").textContent =
      `${order.message} Total: ${formatMoney(order.total_cents)}.`;
    elements.successDialog.showModal();
    refreshStats();
  } catch (error) {
    elements.checkoutError.textContent = error.message;
    elements.checkoutError.hidden = false;
  } finally {
    elements.submitOrder.disabled = false;
    elements.submitOrder.textContent = "Confirm demo order";
  }
}

function registerEvents() {
  elements.productGrid.addEventListener("click", (event) => {
    const button = event.target.closest("[data-add-product]");
    if (button) addProduct(button.dataset.addProduct);
  });

  elements.categoryList.addEventListener("click", (event) => {
    const button = event.target.closest("[data-category]");
    if (!button) return;
    state.category = button.dataset.category;
    renderCategories();
    renderProducts();
  });

  elements.searchInput.addEventListener("input", (event) => {
    state.query = event.target.value;
    renderProducts();
  });

  elements.sortSelect.addEventListener("change", (event) => {
    state.sort = event.target.value;
    renderProducts();
  });

  document.querySelector("#resetFilters").addEventListener("click", () => {
    state.query = "";
    state.category = "All";
    elements.searchInput.value = "";
    renderCategories();
    renderProducts();
  });

  elements.cartItems.addEventListener("click", (event) => {
    const quantityButton = event.target.closest("[data-quantity]");
    if (quantityButton) {
      updateQuantity(
        quantityButton.dataset.productId,
        quantityButton.dataset.quantity === "increase" ? 1 : -1,
      );
      return;
    }
    const removeButton = event.target.closest("[data-remove-product]");
    if (removeButton) removeProduct(removeButton.dataset.removeProduct);
  });

  elements.openCart.addEventListener("click", openCart);
  document
    .querySelector("#closeCart")
    .addEventListener("click", () => closeCart());
  elements.drawerBackdrop.addEventListener("click", () => closeCart());
  document
    .querySelector("#continueShopping")
    .addEventListener("click", () => closeCart());

  document.querySelector("#startCheckout").addEventListener("click", () => {
    elements.checkoutError.hidden = true;
    elements.checkoutTotal.textContent = formatMoney(calculateTotals().total);
    elements.checkoutDialog.showModal();
  });
  document
    .querySelector("#cancelCheckout")
    .addEventListener("click", () => elements.checkoutDialog.close());
  document
    .querySelector("#closeCheckout")
    .addEventListener("click", () => elements.checkoutDialog.close());
  elements.checkoutForm.addEventListener("submit", submitOrder);
  document
    .querySelector("#closeSuccess")
    .addEventListener("click", () => elements.successDialog.close());

  document
    .querySelector("#refreshStats")
    .addEventListener("click", refreshStats);
  elements.themeToggle.addEventListener("click", () => {
    setTheme(
      document.documentElement.dataset.theme === "dark" ? "light" : "dark",
    );
  });

  document.addEventListener("keydown", (event) => {
    const editing = ["INPUT", "TEXTAREA", "SELECT"].includes(
      document.activeElement.tagName,
    );
    if (event.key === "/" && !editing) {
      event.preventDefault();
      elements.searchInput.focus();
    }
    if (
      event.key === "Escape" &&
      elements.cartDrawer.classList.contains("is-open")
    )
      closeCart();
  });
}

function registerServiceWorker() {
  if ("serviceWorker" in navigator && window.isSecureContext) {
    navigator.serviceWorker.register("/sw.js").catch(() => {});
  }
}

initializeTheme();
registerEvents();
renderCart();
loadCatalog();
refreshStats();
registerServiceWorker();
