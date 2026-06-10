const API_BASE = 'http://localhost:8080/api';

// State Variables
let posProducts = [];
let inventoryProducts = [];
let cart = [];
let selectedCategory = 'All';

// Initialize the Application
document.addEventListener('DOMContentLoaded', () => {
    // Start the live clock
    startClock();

    // Load initial view
    switchTab('pos');

    // Hook forms
    document.getElementById('product-form').addEventListener('submit', saveProduct);

    // Initialize Lucide Icons
    lucide.createIcons();
});

// Live Clock Helper
function startClock() {
    const timeEl = document.getElementById('system-time');
    const updateTime = () => {
        const now = new Date();
        timeEl.textContent = now.toLocaleTimeString('en-US', { hour12: false });
    };
    updateTime();
    setInterval(updateTime, 1000);
}

// Navigation Helper
function switchTab(tabId) {
    // Hide all sections
    document.querySelectorAll('.view-section').forEach(sec => sec.classList.remove('active'));
    document.querySelectorAll('.nav-item').forEach(item => item.classList.remove('active'));

    // Show target section
    document.getElementById(`view-${tabId}`).classList.add('active');
    document.getElementById(`btn-${tabId}`).classList.add('active');

    // Set page title
    const titles = {
        pos: 'Cashier (POS)',
        inventory: 'Inventory Manager',
        history: 'Sales Logs',
        revenue: 'Revenue Report'
    };
    document.getElementById('page-title').textContent = titles[tabId];

    // Fetch fresh data for that view
    if (tabId === 'pos') {
    fetchPOSProducts();
    }
    else if (tabId === 'inventory') {
        loadInventory();
    }
    else if (tabId === 'history') {
        loadHistory();
    }
    else if (tabId === 'revenue') {
        loadRevenue();
    }
}

// ==========================================
// POINT OF SALE (POS) LOGIC
// ==========================================

async function fetchPOSProducts() {
    try {
        const res = await fetch(`${API_BASE}/products`);
        if (!res.ok) throw new Error('Failed to load products');
        posProducts = await res.json();
        renderPOSProducts();
        renderCategoryFilters();
    } catch (err) {
        showToast(err.message, 'error');
    }
}

function renderCategoryFilters() {
    const filterContainer = document.getElementById('pos-category-filters');
    // Get unique categories
    const categories = ['All'];
    posProducts.forEach(p => {
        if (!categories.includes(p.category)) {
            categories.push(p.category);
        }
    });

    filterContainer.innerHTML = '';
    categories.forEach(cat => {
        const badge = document.createElement('span');
        badge.className = `filter-badge ${selectedCategory === cat ? 'active' : ''}`;
        badge.textContent = cat;
        badge.onclick = () => {
            selectedCategory = cat;
            renderCategoryFilters();
            renderPOSProducts();
        };
        filterContainer.appendChild(badge);
    });
}

function renderPOSProducts() {
    const container = document.getElementById('pos-products-list');
    container.innerHTML = '';

    const query = document.getElementById('pos-search').value.toLowerCase();

    posProducts.forEach(p => {
        // Apply search and category filter
        const matchesSearch = p.name.toLowerCase().includes(query);
        const matchesCategory = selectedCategory === 'All' || p.category === selectedCategory;

        if (matchesSearch && matchesCategory) {
            const card = document.createElement('div');
            const isOutOfStock = p.stock <= 0;
            card.className = `product-card ${isOutOfStock ? 'out-of-stock' : ''}`;
            card.onclick = () => !isOutOfStock && addToCart(p.id);

            const stockBadgeClass = isOutOfStock ? 'badge-outstock' : 'badge-instock';
            const stockBadgeText = isOutOfStock ? 'OUT OF STOCK' : `IN STOCK: ${p.stock}`;

            card.innerHTML = `
        <span class="stock-tag-badge ${stockBadgeClass}">${stockBadgeText}</span>
        <div>
          <span class="card-category">${p.category}</span>
          <h4 class="card-name">${p.name}</h4>
        </div>
        <div class="card-footer">
          <span class="card-price">Rp ${p.price.toLocaleString('id-ID')}</span>
        </div>
      `;
            container.appendChild(card);
        }
    });
}

function filterPOSProducts() {
    renderPOSProducts();
}

// Cart Management
function addToCart(productId) {
    const product = posProducts.find(p => p.id === productId);
    if (!product) return;

    // Calculate quantity currently in cart
    const cartItem = cart.find(item => item.product_id === productId);
    const currentQtyInCart = cartItem ? cartItem.quantity : 0;

    // Check against available stock
    if (product.stock <= currentQtyInCart) {
        showToast('Insufficient stock available', 'error');
        return;
    }

    if (cartItem) {
        cartItem.quantity++;
        cartItem.subtotal = cartItem.quantity * product.price;
    } else {
        cart.push({
            product_id: product.id,
            product_name: product.name,
            price: product.price,
            quantity: 1,
            subtotal: product.price
        });
    }

    renderCart();
    showToast(`${product.name} added to cart`, 'success');
}

function updateCartQty(productId, change) {
    const itemIndex = cart.findIndex(item => item.product_id === productId);
    if (itemIndex === -1) return;

    const product = posProducts.find(p => p.id === productId);
    const newQty = cart[itemIndex].quantity + change;

    if (newQty <= 0) {
        cart.splice(itemIndex, 1);
    } else {
        // Check stock limit for increment
        if (change > 0 && product.stock < newQty) {
            showToast('No more stock available', 'error');
            return;
        }
        cart[itemIndex].quantity = newQty;
        cart[itemIndex].subtotal = newQty * cart[itemIndex].price;
    }

    renderCart();
}

function removeFromCart(productId) {
    cart = cart.filter(item => item.product_id !== productId);
    renderCart();
}

function clearCart() {
    cart = [];
    renderCart();
}

function renderCart() {
    const list = document.getElementById('cart-items-list');

    if (cart.length === 0) {
        list.innerHTML = `
      <div class="empty-cart-state">
        <i data-lucide="shopping-bag"></i>
        <p>Your shopping cart is empty</p>
      </div>
    `;
        lucide.createIcons();
        document.getElementById('cart-subtotal').textContent = 'Rp 0';
        document.getElementById('cart-total').textContent = 'Rp 0';
        document.getElementById('cash-tendered').value = '';
        document.getElementById('cash-change').textContent = 'Rp 0';
        return;
    }

    list.innerHTML = '';
    let subtotal = 0;

    cart.forEach(item => {
        subtotal += item.subtotal;
        const itemEl = document.createElement('div');
        itemEl.className = 'cart-item';
        itemEl.innerHTML = `
      <div class="cart-item-details">
        <div class="cart-item-name">${item.product_name}</div>
        <div class="cart-item-price">Rp ${item.price.toLocaleString('id-ID')} each</div>
        <button class="btn-remove-item" onclick="removeFromCart(${item.product_id})">Remove</button>
      </div>
      <div class="cart-item-qty-control">
        <button class="btn-qty" onclick="updateCartQty(${item.product_id}, -1)">-</button>
        <span class="cart-item-qty">${item.quantity}</span>
        <button class="btn-qty" onclick="updateCartQty(${item.product_id}, 1)">+</button>
      </div>
      <div class="cart-item-total-col">
        <div class="cart-item-subtotal">Rp ${item.subtotal.toLocaleString('id-ID')}</div>
      </div>
    `;
        list.appendChild(itemEl);
    });

    document.getElementById('cart-subtotal').textContent = `Rp ${subtotal.toLocaleString('id-ID')}`;
    document.getElementById('cart-total').textContent = `Rp ${subtotal.toLocaleString('id-ID')}`;
    calculateChange();
}

function calculateChange() {
    const subtotalText = document.getElementById('cart-total').textContent.replace(/[^\d]/g, '');
    const subtotal = parseInt(subtotalText) || 0;

    const tendered = parseInt(document.getElementById('cash-tendered').value) || 0;
    const changeEl = document.getElementById('cash-change');

    if (tendered < subtotal) {
        changeEl.textContent = 'Insufficient Cash';
        changeEl.style.color = 'var(--danger)';
    } else {
        const change = tendered - subtotal;
        changeEl.textContent = `Rp ${change.toLocaleString('id-ID')}`;
        changeEl.style.color = 'var(--success)';
    }
}

async function checkoutCart() {
    if (cart.length === 0) {
        showToast('Cart is empty', 'error');
        return;
    }

    const subtotalText = document.getElementById('cart-total').textContent.replace(/[^\d]/g, '');
    const subtotal = parseInt(subtotalText) || 0;
    const tendered = parseInt(document.getElementById('cash-tendered').value) || 0;

    if (tendered < subtotal) {
        showToast('Tendered cash is less than purchase total', 'error');
        return;
    }

    // Format to match transaction input
    // Make a fixed size array of 10 items
    const payloadItems = Array(10).fill({ product_id: 0, quantity: 0 });
    cart.forEach((item, idx) => {
        if (idx < 10) {
            payloadItems[idx] = {
                product_id: item.product_id,
                quantity: item.quantity
            };
        }
    });

    try {
        const res = await fetch(`${API_BASE}/transactions`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ items: payloadItems })
        });

        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'Checkout failed');

        showToast(`Order processed successfully! ID: #${data.id}`, 'success');
        clearCart();
        fetchPOSProducts();
    } catch (err) {
        showToast(err.message, 'error');
    }
}

// ==========================================
// INVENTORY LOGIC
// ==========================================

async function loadInventory() {
    const sortBySelect = document.getElementById('inventory-sort-by').value;
    let url = `${API_BASE}/products`;

    if (sortBySelect) {
        const [field, order] = sortBySelect.split('_');
        url += `?sort_by=${field}&order=${order}`;
    }

    try {
        const res = await fetch(url);
        if (!res.ok) throw new Error('Failed to load inventory');
        inventoryProducts = await res.json();
        renderInventoryTable(inventoryProducts);
    } catch (err) {
        showToast(err.message, 'error');
    }
}

function renderInventoryTable(products) {
    const tbody = document.getElementById('inventory-table-body');
    tbody.innerHTML = '';

    if (products.length === 0) {
        tbody.innerHTML = `<tr><td colspan="6" style="text-align: center; color: var(--text-muted);">No products found</td></tr>`;
        return;
    }

    products.forEach(p => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
      <td><strong>#${p.id}</strong></td>
      <td>${p.name}</td>
      <td><span class="badge-category">${p.category}</span></td>
      <td>Rp ${p.price.toLocaleString('id-ID')}</td>
      <td>
        <span class="${p.stock < 10 ? 'low-stock' : ''}" style="${p.stock < 10 ? 'color: var(--danger); font-weight:600;' : ''}">
          ${p.stock}
        </span>
      </td>
      <td class="text-right">
        <div class="row-actions">
          <button class="btn-icon" onclick="openEditModal(${p.id})" title="Edit Product">
            <i data-lucide="edit-3" style="width: 16px; height:16px;"></i>
          </button>
          <button class="btn-icon btn-danger" onclick="deleteProduct(${p.id})" title="Delete Product" style="border:none;">
            <i data-lucide="trash-2" style="width: 16px; height:16px; color: var(--danger);"></i>
          </button>
        </div>
      </td>
    `;
        tbody.appendChild(tr);
    });

    lucide.createIcons();
}

async function searchInventory() {
    const searchType = document.getElementById('inventory-search-type').value;
    const query = document.getElementById('inventory-search-query').value.trim();

    if (!query) {
        loadInventory();
        return;
    }

    let url = `${API_BASE}/products?`;
    if (searchType === 'name') {
        url += `search_name=${encodeURIComponent(query)}`;
    } else {
        url += `search_id=${encodeURIComponent(query)}`;
    }

    try {
        const res = await fetch(url);
        if (!res.ok) throw new Error('Search request failed');
        const results = await res.json();
        renderInventoryTable(results);
        showToast(`Search completed. Found ${results.length} item(s).`, 'success');
    } catch (err) {
        showToast(err.message, 'error');
    }
}

function resetInventoryView() {
    document.getElementById('inventory-search-query').value = '';
    document.getElementById('inventory-sort-by').value = 'id_asc';
    loadInventory();
}

async function deleteProduct(id) {
    if (!confirm(`Are you sure you want to delete product #${id}?`)) return;

    try {
        const res = await fetch(`${API_BASE}/products?id=${id}`, {
            method: 'DELETE'
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'Failed to delete');

        showToast('Product deleted', 'success');
        loadInventory();
    } catch (err) {
        showToast(err.message, 'error');
    }
}

// Modal Form handling
function openAddModal() {
    document.getElementById('modal-title').textContent = 'Add New Product';
    document.getElementById('product-form-id').value = '';
    document.getElementById('product-form').reset();
    document.getElementById('product-modal').classList.add('active');
}

function openEditModal(id) {
    const product = inventoryProducts.find(p => p.id === id);
    if (!product) return;

    document.getElementById('modal-title').textContent = `Edit Product #${id}`;
    document.getElementById('product-form-id').value = product.id;
    document.getElementById('product-name').value = product.name;
    document.getElementById('product-category').value = product.category;
    document.getElementById('product-price').value = product.price;
    document.getElementById('product-stock').value = product.stock;

    document.getElementById('product-modal').classList.add('active');
}

function closeModal() {
    document.getElementById('product-modal').classList.remove('active');
}

async function saveProduct(event) {
    event.preventDefault();

    const idVal = document.getElementById('product-form-id').value;
    const name = document.getElementById('product-name').value;
    const category = document.getElementById('product-category').value;
    const price = parseInt(document.getElementById('product-price').value);
    const stock = parseInt(document.getElementById('product-stock').value);

    const isEdit = idVal !== '';
    const payload = {
        name,
        category,
        price,
        stock
    };
    if (isEdit) {
        payload.id = parseInt(idVal);
    }

    try {
        const res = await fetch(`${API_BASE}/products`, {
            method: isEdit ? 'PUT' : 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });

        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'Save failed');

        showToast(isEdit ? 'Product updated' : 'Product created', 'success');
        closeModal();
        loadInventory();
    } catch (err) {
        showToast(err.message, 'error');
    }
}

// ==========================================
// SALES HISTORY / TRANSACTION LOGS LOGIC
// ==========================================

async function loadHistory() {
    const sortBySelect = document.getElementById('history-sort-by').value;
    let url = `${API_BASE}/transactions`;

    if (sortBySelect) {
        const [field, order] = sortBySelect.split('_');
        url += `?sort_by=${field}&order=${order}`;
    }

    try {
        const res = await fetch(url);
        if (!res.ok) throw new Error('Failed to load transaction history');
        const transactions = await res.json();
        renderHistory(transactions);
    } catch (err) {
        showToast(err.message, 'error');
    }
}

function renderHistory(transactions) {
    const container = document.getElementById('history-list');
    container.innerHTML = '';

    if (transactions.length === 0) {
        container.innerHTML = `
      <div style="text-align: center; color: var(--text-muted); padding: 3rem; background: white; border-radius: var(--radius-md); border: 1px solid var(--border)">
        <p>No transaction history recorded yet</p>
      </div>
    `;
        return;
    }

    transactions.forEach(t => {
        const card = document.createElement('div');
        card.className = 'history-card';

        let itemsRows = '';
        t.items.forEach(item => {
            itemsRows += `
        <tr>
          <td>${item.product_name} (ID: #${item.product_id})</td>
          <td>${item.quantity} units</td>
          <td class="text-right">Rp ${item.subtotal.toLocaleString('id-ID')}</td>
        </tr>
      `;
        });

        card.innerHTML = `
      <div class="history-card-header">
        <span class="history-tx-id">Invoice: TX-${String(t.id).padStart(4, '0')}</span>
        <span class="history-tx-date">${t.date}</span>
      </div>
      <div class="history-card-body">
        <table class="history-items-table">
          <thead>
            <tr>
              <th>Product Details</th>
              <th>Quantity</th>
              <th class="text-right">Subtotal</th>
            </tr>
          </thead>
          <tbody>
            ${itemsRows}
          </tbody>
        </table>
        <div class="history-tx-total-row">
          <span>Amount Paid</span>
          <span>Rp ${t.total.toLocaleString('id-ID')}</span>
        </div>
      </div>
    `;
        container.appendChild(card);
    });
}

// ==========================================
// REVENUE REPORT
// ==========================================

async function loadRevenue() {

    try {

        const res = await fetch(`${API_BASE}/revenue`);

        if (!res.ok) {
            throw new Error('Failed to load revenue');
        }

        const data = await res.json();

        document.getElementById('revenue-date').textContent =
            data.date;

        document.getElementById('revenue-total').textContent =
            `Rp ${data.revenue.toLocaleString('id-ID')}`;

    }
    catch (err) {
        showToast(err.message, 'error');
    }
}

// ==========================================
// TOAST NOTIFICATIONS HELPER
// ==========================================

function showToast(message, type = 'success') {
    const container = document.getElementById('toast-container');
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;

    const icon = type === 'success' ? 'check-circle' : 'alert-circle';

    toast.innerHTML = `
    <i data-lucide="${icon}"></i>
    <span>${message}</span>
  `;
    container.appendChild(toast);
    lucide.createIcons();

    // Slide out and remove
    setTimeout(() => {
        toast.style.animation = 'toastSlideIn 0.3s cubic-bezier(0.16, 1, 0.3, 1) reverse';
        setTimeout(() => {
            toast.remove();
        }, 300);
    }, 3000);
}
