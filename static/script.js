let currentCategoryId = null;
let cart = JSON.parse(localStorage.getItem('market_cart')) || [];

const isStorePage = !!document.getElementById('cartList');
const isAdminPage = !!document.getElementById('itemName');

async function init() {
    try {
        const res = await fetch('/api/categories');
        const cats = await res.json();
        
        const menu = document.getElementById('categoryMenu');
        const select = document.getElementById('itemCategory');

        if (menu) menu.innerHTML = '';
        if (select) select.innerHTML = '';

        cats.forEach((c, index) => {
            if (menu) {
                let btn = document.createElement('button');
                btn.innerText = c.name;
                btn.id = `cat-btn-${c.id}`;
                btn.onclick = () => selectCategory(c.id);
                menu.appendChild(btn);
            }

            if (select) {
                let opt = document.createElement('option');
                opt.value = c.id;
                opt.innerText = c.name;
                select.appendChild(opt);
            }

            if (index === 0) currentCategoryId = c.id;
        });
        
        if (currentCategoryId) selectCategory(currentCategoryId);
        if (isStorePage) renderCart();
        
    } catch (err) {
        console.error("Ошибка при инициализации:", err);
    }
}

async function selectCategory(catId) {
    currentCategoryId = catId;
    const buttons = document.querySelectorAll('.category-tabs button');
    buttons.forEach(btn => btn.classList.remove('active'));
    
    const activeBtn = document.getElementById(`cat-btn-${catId}`);
    if (activeBtn) activeBtn.classList.add('active');

    try {
        const res = await fetch(`/api/items?category_id=${catId}`);
        const items = await res.json();
        const list = document.getElementById('itemsList');
        
        if (!list) return;
        list.innerHTML = '';

        if (items.length === 0) {
            list.innerHTML = '<p class="placeholder-text">В этой категории пока нет товаров.</p>';
            return;
        }

        items.forEach(i => {
            let actionButtons = '';
            if (isStorePage) {
                actionButtons = `<button class="btn-buy" onclick="addToCart('${i.name}', ${i.price})">Купить</button>`;
            } else if (isAdminPage) {
                actionButtons = `<button class="btn-delete" onclick="deleteItem(${i.id})">🗑 Удалить</button>`;
            }

            list.innerHTML += `
                <div class="product-card">
                    <h3>${i.name}</h3>
                    <div class="price">${i.price.toLocaleString()} руб.</div>
                    <div class="actions">
                        ${actionButtons}
                    </div>
                </div>
            `;
        });
    } catch (err) {
        console.error(err);
    }
}

async function deleteItem(id) {
    if (!confirm('Вы уверены, что хотите удалить этот товар?')) return;
    try {
        const res = await fetch(`/api/items?id=${id}`, { method: 'DELETE' });
        if (res.ok) selectCategory(currentCategoryId);
    } catch (err) {
        console.error(err);
    }
}

function addToCart(name, price) {
    cart.push({ name, price });
    saveCart();
}

function renderCart() {
    const cartList = document.getElementById('cartList');
    const totalSumSpan = document.getElementById('cartTotalSum');
    if (!cartList || !totalSumSpan) return;
    
    cartList.innerHTML = '';
    if (cart.length === 0) {
        cartList.innerHTML = '<p class="placeholder-text">Корзина пуста</p>';
        totalSumSpan.innerText = '0';
        return;
    }

    let total = 0;
    cart.forEach(item => {
        total += item.price;
        cartList.innerHTML += `
            <div class="cart-item">
                <span>${item.name}</span>
                <strong>${item.price.toLocaleString()} руб.</strong>
            </div>
        `;
    });
    totalSumSpan.innerText = total.toLocaleString();
}

function clearCart() {
    cart = [];
    saveCart();
}

function saveCart() {
    localStorage.setItem('market_cart', JSON.stringify(cart));
    renderCart();
}

async function addItem() {
    const nameInput = document.getElementById('itemName');
    const priceInput = document.getElementById('itemPrice');
    const catSelect = document.getElementById('itemCategory');

    if (!nameInput.value || !priceInput.value || priceInput.value <= 0) {
        alert('Заполните поля корректно.');
        return;
    }

    const data = {
        name: nameInput.value,
        price: parseFloat(priceInput.value),
        category_id: parseInt(catSelect.value)
    };

    try {
        const res = await fetch('/api/items', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });

        if (res.ok) {
            alert('Товар успешно добавлен!');
            nameInput.value = '';
            priceInput.value = '';
            if (data.category_id === currentCategoryId) selectCategory(currentCategoryId);
        }
    } catch (err) {
        console.error(err);
    }
}

init();