let suppliers = [];
let products = [];
let orders = [];
let currentPage = 'suppliers';

document.addEventListener('DOMContentLoaded', function() {
    initNavigation();
    loadSuppliers();
    loadProducts();
    loadOrders();
    loadReceipts();
    loadInventory();
    loadInventoryLogs();
    loadEvaluations();
    loadRestockSuggestions();
    initForms();
});

function initNavigation() {
    document.querySelectorAll('.nav-item').forEach(item => {
        item.addEventListener('click', function() {
            document.querySelectorAll('.nav-item').forEach(i => i.classList.remove('active'));
            document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
            this.classList.add('active');
            const pageId = this.getAttribute('data-page');
            document.getElementById(pageId).classList.add('active');
            currentPage = pageId;
        });
    });
}

function initForms() {
    document.getElementById('supplierForm').addEventListener('submit', saveSupplier);
    document.getElementById('productForm').addEventListener('submit', saveProduct);
    document.getElementById('orderForm').addEventListener('submit', saveOrder);
    document.getElementById('receiptForm').addEventListener('submit', saveReceipt);
    document.getElementById('inventoryForm').addEventListener('submit', saveInventory);
}

async function loadSuppliers() {
    const res = await fetch('/api/suppliers');
    suppliers = await res.json();
    renderSuppliers();
    renderSupplierSelects();
}

function renderSuppliers() {
    const tbody = document.getElementById('supplierTable');
    tbody.innerHTML = suppliers.map(s => `
        <tr>
            <td>${s.id}</td>
            <td>${s.name}</td>
            <td>${s.contact || '-'}</td>
            <td class="stars">${'★'.repeat(s.rating)}${'☆'.repeat(5-s.rating)}</td>
            <td>${s.payment_days}天</td>
            <td>${s.category || '-'}</td>
            <td class="action-buttons">
                <button class="btn btn-sm btn-primary" onclick="editSupplier(${s.id})">编辑</button>
                <button class="btn btn-sm btn-danger" onclick="deleteSupplier(${s.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function renderSupplierSelects() {
    const options = suppliers.map(s => `<option value="${s.id}">${s.name}</option>`).join('');
    document.getElementById('productSupplierId').innerHTML = options;
    document.getElementById('orderSupplierId').innerHTML = options;
}

function openSupplierModal(supplier = null) {
    document.getElementById('supplierId').value = supplier ? supplier.id : '';
    document.getElementById('supplierName').value = supplier ? supplier.name : '';
    document.getElementById('supplierContact').value = supplier ? supplier.contact : '';
    document.getElementById('supplierRating').value = supplier ? supplier.rating : 3;
    document.getElementById('supplierPaymentDays').value = supplier ? supplier.payment_days : 30;
    document.getElementById('supplierCategory').value = supplier ? supplier.category : '';
    document.getElementById('supplierModal').classList.add('active');
}

function editSupplier(id) {
    const supplier = suppliers.find(s => s.id === id);
    openSupplierModal(supplier);
}

async function saveSupplier(e) {
    e.preventDefault();
    const id = document.getElementById('supplierId').value;
    const data = {
        name: document.getElementById('supplierName').value,
        contact: document.getElementById('supplierContact').value,
        rating: parseInt(document.getElementById('supplierRating').value),
        payment_days: parseInt(document.getElementById('supplierPaymentDays').value),
        category: document.getElementById('supplierCategory').value
    };
    if (id) {
        await fetch(`/api/suppliers/${id}`, {
            method: 'PUT',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify(data)
        });
    } else {
        await fetch('/api/suppliers', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify(data)
        });
    }
    closeModal('supplierModal');
    loadSuppliers();
}

async function deleteSupplier(id) {
    if (confirm('确定要删除这个供应商吗？')) {
        await fetch(`/api/suppliers/${id}`, {method: 'DELETE'});
        loadSuppliers();
    }
}

async function loadProducts() {
    const res = await fetch('/api/products');
    products = await res.json();
    renderProducts();
}

function renderProducts() {
    const tbody = document.getElementById('productTable');
    tbody.innerHTML = products.map(p => `
        <tr>
            <td>${p.id}</td>
            <td>${p.name}</td>
            <td>${p.sku}</td>
            <td>${p.category || '-'}</td>
            <td>${p.unit}</td>
            <td>¥${p.price.toFixed(2)}</td>
            <td>${p.supplier_name || '-'}</td>
            <td class="action-buttons">
                <button class="btn btn-sm btn-primary" onclick="editProduct(${p.id})">编辑</button>
                <button class="btn btn-sm btn-danger" onclick="deleteProduct(${p.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function openProductModal(product = null) {
    document.getElementById('productId').value = product ? product.id : '';
    document.getElementById('productName').value = product ? product.name : '';
    document.getElementById('productSku').value = product ? product.sku : '';
    document.getElementById('productCategory').value = product ? product.category : '';
    document.getElementById('productUnit').value = product ? product.unit : '个';
    document.getElementById('productPrice').value = product ? product.price : '';
    document.getElementById('productSupplierId').value = product ? product.supplier_id : '';
    document.getElementById('productModal').classList.add('active');
}

function editProduct(id) {
    const product = products.find(p => p.id === id);
    openProductModal(product);
}

async function saveProduct(e) {
    e.preventDefault();
    const id = document.getElementById('productId').value;
    const data = {
        name: document.getElementById('productName').value,
        sku: document.getElementById('productSku').value,
        category: document.getElementById('productCategory').value,
        unit: document.getElementById('productUnit').value,
        price: parseFloat(document.getElementById('productPrice').value),
        supplier_id: parseInt(document.getElementById('productSupplierId').value)
    };
    if (id) {
        await fetch(`/api/products/${id}`, {
            method: 'PUT',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify(data)
        });
    } else {
        await fetch('/api/products', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify(data)
        });
    }
    closeModal('productModal');
    loadProducts();
}

async function deleteProduct(id) {
    if (confirm('确定要删除这个商品吗？')) {
        await fetch(`/api/products/${id}`, {method: 'DELETE'});
        loadProducts();
        loadInventory();
    }
}

async function loadOrders() {
    const res = await fetch('/api/orders');
    orders = await res.json();
    renderOrders();
}

function renderOrders() {
    const tbody = document.getElementById('orderTable');
    const statusMap = {
        'draft': '草稿',
        'submitted': '已提交',
        'confirmed': '已确认',
        'shipped': '已发货',
        'received': '已收货'
    };
    const statusClass = {
        'draft': 'badge-draft',
        'submitted': 'badge-submitted',
        'confirmed': 'badge-confirmed',
        'shipped': 'badge-shipped',
        'received': 'badge-received'
    };
    const nextStatus = {
        'draft': 'submitted',
        'submitted': 'confirmed',
        'confirmed': 'shipped',
        'shipped': 'received'
    };
    tbody.innerHTML = orders.map(o => `
        <tr>
            <td>${o.order_no}</td>
            <td>${o.supplier_name}</td>
            <td>${o.product_name}</td>
            <td>${o.quantity}</td>
            <td>¥${o.total_amount.toFixed(2)}</td>
            <td>${new Date(o.expected_delivery).toLocaleDateString()}</td>
            <td><span class="badge ${statusClass[o.status]}">${statusMap[o.status]}</span></td>
            <td>${new Date(o.created_at).toLocaleDateString()}</td>
            <td class="action-buttons">
                ${nextStatus[o.status] ? `<button class="btn btn-sm btn-success" onclick="updateOrderStatus(${o.id}, '${nextStatus[o.status]}')">
                    ${o.status === 'draft' ? '提交' : o.status === 'submitted' ? '确认' : o.status === 'confirmed' ? '发货' : '收货'}
                </button>` : ''}
                ${o.status === 'draft' ? `<button class="btn btn-sm btn-danger" onclick="deleteOrder(${o.id})">删除</button>` : ''}
            </td>
        </tr>
    `).join('');
}

function openOrderModal() {
    document.getElementById('orderSupplierId').value = suppliers[0]?.id || '';
    loadSupplierProducts();
    document.getElementById('orderQuantity').value = '';
    const tomorrow = new Date();
    tomorrow.setDate(tomorrow.getDate() + 7);
    document.getElementById('orderExpectedDelivery').value = tomorrow.toISOString().split('T')[0];
    document.getElementById('orderModal').classList.add('active');
}

function loadSupplierProducts() {
    const supplierId = parseInt(document.getElementById('orderSupplierId').value);
    const supplierProducts = products.filter(p => p.supplier_id === supplierId);
    document.getElementById('orderProductId').innerHTML = supplierProducts.map(p => 
        `<option value="${p.id}" data-price="${p.price}">${p.name} - ¥${p.price.toFixed(2)}</option>`
    ).join('');
}

async function saveOrder(e) {
    e.preventDefault();
    const productSelect = document.getElementById('orderProductId');
    const selectedOption = productSelect.options[productSelect.selectedIndex];
    const data = {
        supplier_id: parseInt(document.getElementById('orderSupplierId').value),
        product_id: parseInt(productSelect.value),
        quantity: parseInt(document.getElementById('orderQuantity').value),
        unit_price: parseFloat(selectedOption.getAttribute('data-price')),
        expected_delivery: new Date(document.getElementById('orderExpectedDelivery').value)
    };
    await fetch('/api/orders', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(data)
    });
    closeModal('orderModal');
    loadOrders();
}

async function updateOrderStatus(id, status) {
    if (confirm(`确定要${status === 'submitted' ? '提交' : status === 'confirmed' ? '确认' : status === 'shipped' ? '标记发货' : '标记收货'}吗？`)) {
        await fetch(`/api/orders/status/${id}/${status}`, {method: 'PUT'});
        loadOrders();
        loadInventory();
    }
}

async function deleteOrder(id) {
    if (confirm('确定要删除这个订单吗？')) {
        await fetch(`/api/orders/${id}`, {method: 'DELETE'});
        loadOrders();
    }
}

async function loadReceipts() {
    const res = await fetch('/api/receipts');
    const receipts = await res.json();
    renderReceipts(receipts);
    renderReceiptOrderSelect();
}

function renderReceipts(receipts) {
    const tbody = document.getElementById('receiptTable');
    tbody.innerHTML = receipts.map(r => `
        <tr>
            <td>${r.id}</td>
            <td>${r.order_no}</td>
            <td>${r.product_name}</td>
            <td>${r.quantity}</td>
            <td>${new Date(r.received_at).toLocaleString()}</td>
        </tr>
    `).join('');
}

function renderReceiptOrderSelect() {
    const pendingOrders = orders.filter(o => o.status === 'confirmed' || o.status === 'shipped');
    document.getElementById('receiptOrderId').innerHTML = pendingOrders.map(o => 
        `<option value="${o.id}" data-product="${o.product_name}" data-qty="${o.quantity}" data-product-id="${o.product_id}">
            ${o.order_no} - ${o.supplier_name} - ${o.product_name}
        </option>`
    ).join('');
    if (pendingOrders.length > 0) {
        loadOrderInfo();
    }
}

function openReceiptModal() {
    renderReceiptOrderSelect();
    document.getElementById('receiptQty').value = '';
    document.getElementById('receiptModal').classList.add('active');
}

function loadOrderInfo() {
    const select = document.getElementById('receiptOrderId');
    if (select.options.length > 0) {
        const option = select.options[select.selectedIndex];
        document.getElementById('receiptProductName').value = option.getAttribute('data-product');
        document.getElementById('receiptOrderQty').value = option.getAttribute('data-qty');
        fetch(`/api/receipts`)
            .then(res => res.json())
            .then(receipts => {
                const orderId = parseInt(select.value);
                const totalReceived = receipts.filter(r => r.order_id === orderId).reduce((sum, r) => sum + r.quantity, 0);
                document.getElementById('receiptReceivedQty').value = totalReceived;
            });
    }
}

async function saveReceipt(e) {
    e.preventDefault();
    const select = document.getElementById('receiptOrderId');
    const option = select.options[select.selectedIndex];
    const data = {
        order_id: parseInt(select.value),
        product_id: parseInt(option.getAttribute('data-product-id')),
        quantity: parseInt(document.getElementById('receiptQty').value)
    };
    await fetch('/api/receipts', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(data)
    });
    closeModal('receiptModal');
    loadReceipts();
    loadOrders();
    loadInventory();
    loadInventoryLogs();
}

async function loadInventory() {
    const res = await fetch('/api/inventory');
    const inventory = await res.json();
    renderInventory(inventory);
    renderInventoryAlerts(inventory);
}

function renderInventory(inventory) {
    const tbody = document.getElementById('inventoryTable');
    tbody.innerHTML = inventory.map(inv => `
        <tr>
            <td>${inv.id}</td>
            <td>${inv.product_name}</td>
            <td>${inv.current_stock}</td>
            <td>${inv.safety_stock}</td>
            <td>${inv.unit}</td>
            <td><span class="badge ${inv.below_safety ? 'badge-warning' : 'badge-success'}">
                ${inv.below_safety ? '低于安全线' : '正常'}
            </span></td>
            <td>
                <button class="btn btn-sm btn-primary" onclick="openInventoryModal(${inv.product_id}, '${inv.product_name}', ${inv.safety_stock})">
                    设置安全库存
                </button>
            </td>
        </tr>
    `).join('');
}

function renderInventoryAlerts(inventory) {
    const alerts = inventory.filter(inv => inv.below_safety);
    const alertBox = document.getElementById('inventoryAlert');
    if (alerts.length > 0) {
        alertBox.innerHTML = `<div class="alert-box alert-warning">
            ⚠️ 警告：有 ${alerts.length} 种商品库存低于安全线！请及时补货。
        </div>`;
    } else {
        alertBox.innerHTML = '';
    }
}

function openInventoryModal(productId, productName, safetyStock) {
    document.getElementById('inventoryProductId').value = productId;
    document.getElementById('inventoryProductName').value = productName;
    document.getElementById('inventorySafetyStock').value = safetyStock;
    document.getElementById('inventoryModal').classList.add('active');
}

async function saveInventory(e) {
    e.preventDefault();
    const data = {
        product_id: parseInt(document.getElementById('inventoryProductId').value),
        safety_stock: parseInt(document.getElementById('inventorySafetyStock').value)
    };
    await fetch('/api/inventory', {
        method: 'PUT',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(data)
    });
    closeModal('inventoryModal');
    loadInventory();
    loadRestockSuggestions();
}

async function loadInventoryLogs() {
    const res = await fetch('/api/inventory/logs');
    const logs = await res.json();
    renderInventoryLogs(logs);
}

function renderInventoryLogs(logs) {
    const typeMap = {'receive': '收货', 'ship': '发货', 'adjust': '调整'};
    const tbody = document.getElementById('inventoryLogTable');
    tbody.innerHTML = logs.map(l => `
        <tr>
            <td>${l.id}</td>
            <td>${l.product_name}</td>
            <td>${typeMap[l.type] || l.type}</td>
            <td style="color: ${l.type === 'receive' ? 'green' : 'red'}">${l.type === 'receive' ? '+' : ''}${l.quantity}</td>
            <td>${l.stock_before}</td>
            <td>${l.stock_after}</td>
            <td>${l.reference || '-'}</td>
            <td>${new Date(l.created_at).toLocaleString()}</td>
        </tr>
    `).join('');
}

async function loadEvaluations() {
    const res = await fetch('/api/evaluations');
    const evaluations = await res.json();
    renderEvaluations(evaluations);
}

function renderEvaluations(evaluations) {
    const tbody = document.getElementById('evaluationTable');
    tbody.innerHTML = evaluations.map(e => `
        <tr>
            <td>${e.supplier_name}</td>
            <td>
                ${e.on_time_rate.toFixed(1)}%
                <div class="score-bar"><div class="score-fill" style="width: ${e.on_time_rate}%"></div></div>
            </td>
            <td>
                ${e.quality_rate.toFixed(1)}%
                <div class="score-bar"><div class="score-fill" style="width: ${e.quality_rate}%"></div></div>
            </td>
            <td>
                ${e.price_stability.toFixed(1)}%
                <div class="score-bar"><div class="score-fill" style="width: ${e.price_stability}%"></div></div>
            </td>
            <td><strong>${e.overall_score.toFixed(1)}分</strong></td>
        </tr>
    `).join('');
}

async function loadRestockSuggestions() {
    const res = await fetch('/api/restock-suggestions');
    const suggestions = await res.json();
    renderRestockSuggestions(suggestions);
}

function renderRestockSuggestions(suggestions) {
    const container = document.getElementById('restockList');
    if (suggestions.length === 0) {
        container.innerHTML = '<div class="alert-box" style="background: #d4edda; color: #155724;">✅ 所有商品库存充足，无需补货。</div>';
        return;
    }
    container.innerHTML = `
        <div class="alert-box alert-warning">
            ⚠️ 检测到 ${suggestions.length} 种商品库存不足，建议及时补货。
        </div>
        <table class="table">
            <thead>
                <tr>
                    <th>商品名称</th>
                    <th>当前库存</th>
                    <th>安全库存</th>
                    <th>建议采购量</th>
                    <th>推荐供应商</th>
                    <th>操作</th>
                </tr>
            </thead>
            <tbody>
                ${suggestions.map(s => `
                    <tr>
                        <td>${s.product_name}</td>
                        <td style="color: #dc3545; font-weight: bold;">${s.current_stock}</td>
                        <td>${s.safety_stock}</td>
                        <td style="color: #28a745; font-weight: bold;">${s.suggested_qty}</td>
                        <td>${s.best_supplier || '-'}</td>
                        <td><button class="btn btn-sm btn-primary" onclick="quickCreateOrder(${s.product_id}, ${s.best_supplier_id}, ${s.suggested_qty})">快速下单</button></td>
                    </tr>
                `).join('')}
            </tbody>
        </table>
    `;
}

function quickCreateOrder(productId, supplierId, quantity) {
    document.getElementById('orderSupplierId').value = supplierId;
    loadSupplierProducts();
    setTimeout(() => {
        document.getElementById('orderProductId').value = productId;
        document.getElementById('orderQuantity').value = quantity;
        const deliveryDate = new Date();
        deliveryDate.setDate(deliveryDate.getDate() + 7);
        document.getElementById('orderExpectedDelivery').value = deliveryDate.toISOString().split('T')[0];
        document.getElementById('orderModal').classList.add('active');
        document.querySelector('.nav-item[data-page="orders"]').click();
    }, 100);
}

function closeModal(modalId) {
    document.getElementById(modalId).classList.remove('active');
}

document.querySelectorAll('.modal').forEach(modal => {
    modal.addEventListener('click', function(e) {
        if (e.target === this) {
            this.classList.remove('active');
        }
    });
});
