const API_BASE = '/api';
let currentMonth = new Date();
let currentTab = 'dashboard';
let scrapeData = null;
let thankYouTemplates = [];

function switchTab(tab) {
    currentTab = tab;
    document.querySelectorAll('.tab-content').forEach(el => el.classList.remove('active'));
    document.querySelectorAll('.tab-btn').forEach(el => el.classList.remove('active'));
    document.getElementById('tab-' + tab).classList.add('active');
    document.querySelector(`.tab-btn[data-tab="${tab}"]`).classList.add('active');
    loadTabData(tab);
}

function loadTabData(tab) {
    switch(tab) {
        case 'dashboard':
            loadDashboard();
            break;
        case 'recipients':
            loadRecipients();
            loadGroupOptions('group-filter');
            break;
        case 'inspirations':
            loadInspirations();
            break;
        case 'gifts':
            loadGifts();
            loadGiftHistory();
            loadRecipientOptions('gift-recipient-filter');
            break;
        case 'calendar':
            loadCalendar();
            loadCalendarStats();
            break;
        case 'budget':
            loadBudgetYearOptions();
            loadBudgetSummary();
            loadBudgets();
            break;
        case 'thanks':
            loadReceivedGifts();
            loadReturnTodos();
            loadThankYouTemplates();
            break;
        case 'balance':
            loadBalanceYearOptions();
            loadBalanceSheet();
            break;
        case 'search':
            loadRecommendations();
            loadRecipientOptions('rec-recipient');
            break;
        case 'social':
            loadGuides();
            loadFeed();
            loadCollabs();
            loadShares();
            loadRecipientOptions('collab-recipient');
            break;
    }
}

async function api(url, options = {}) {
    const defaultOptions = {
        headers: { 'Content-Type': 'application/json' }
    };
    if (options.body) {
        options.body = JSON.stringify(options.body);
    }
    const res = await fetch(API_BASE + url, { ...defaultOptions, ...options });
    const data = await res.json();
    if (data.code !== 0) {
        toast(data.message || '操作失败', 'error');
        throw new Error(data.message);
    }
    return data.data;
}

function toast(message, type = 'success') {
    const toast = document.getElementById('toast');
    document.getElementById('toast-message').textContent = message;
    toast.style.background = type === 'error' ? '#EF4444' : '#10B981';
    toast.classList.remove('translate-y-20', 'opacity-0');
    setTimeout(() => {
        toast.classList.add('translate-y-20', 'opacity-0');
    }, 3000);
}

function openModal(id) {
    document.getElementById(id).classList.add('active');
    if (id === 'recipient-modal') loadGroupOptions('recipient-group');
    if (id === 'inspiration-modal') loadRecipientOptions('inspiration-recipient');
    if (id === 'gift-modal') loadRecipientOptions('gift-recipient');
    if (id === 'budget-modal') loadRecipientOptions('budget-recipient');
    if (id === 'convert-modal') loadRecipientOptions('convert-recipient');
    if (id === 'collab-modal') loadRecipientOptions('collab-recipient');
}

function closeModal(id) {
    document.getElementById(id).classList.remove('active');
    const form = document.querySelector(`#${id} form`);
    if (form) form.reset();
}

function formatMoney(amount) {
    return '¥' + Number(amount || 0).toFixed(2);
}

function formatDate(date) {
    if (!date) return '-';
    const d = new Date(date);
    return d.toLocaleDateString('zh-CN');
}

function daysUntil(date) {
    const d = new Date(date);
    const now = new Date();
    now.setHours(0, 0, 0, 0);
    const diff = Math.ceil((d - now) / (1000 * 60 * 60 * 24));
    return diff;
}

async function loadGroupOptions(selectId) {
    const groups = await api('/groups');
    const select = document.getElementById(selectId);
    const currentValue = select.value;
    if (selectId === 'group-filter') {
        select.innerHTML = '<option value="">全部分组</option>' + 
            groups.map(g => `<option value="${g.id}">${g.name}</option>`).join('');
    } else {
        select.innerHTML = '<option value="">请选择</option>' + 
            groups.map(g => `<option value="${g.id}">${g.name}</option>`).join('');
    }
    select.value = currentValue;
}

async function loadRecipientOptions(selectId) {
    const recipients = await api('/recipients');
    const select = document.getElementById(selectId);
    const currentValue = select.value;
    if (selectId === 'budget-recipient') {
        select.innerHTML = '<option value="">全局预算</option>' + 
            recipients.map(r => `<option value="${r.id}">${r.name}</option>`).join('');
    } else if (selectId === 'gift-recipient-filter' || selectId === 'rec-recipient') {
        select.innerHTML = '<option value="">全部</option>' + 
            recipients.map(r => `<option value="${r.id}">${r.name}</option>`).join('');
    } else if (selectId === 'inspiration-recipient') {
        select.innerHTML = '<option value="">不指定</option>' + 
            recipients.map(r => `<option value="${r.id}">${r.name}</option>`).join('');
    } else {
        select.innerHTML = '<option value="">请选择</option>' + 
            recipients.map(r => `<option value="${r.id}">${r.name}</option>`).join('');
    }
    select.value = currentValue;
}

function loadBudgetYearOptions() {
    const select = document.getElementById('budget-year');
    const currentYear = new Date().getFullYear();
    select.innerHTML = '';
    for (let y = currentYear - 2; y <= currentYear + 2; y++) {
        const opt = document.createElement('option');
        opt.value = y;
        opt.textContent = y + '年';
        if (y === currentYear) opt.selected = true;
        select.appendChild(opt);
    }
}

function loadBalanceYearOptions() {
    const select = document.getElementById('balance-year');
    const currentYear = new Date().getFullYear();
    select.innerHTML = '';
    for (let y = currentYear - 5; y <= currentYear; y++) {
        const opt = document.createElement('option');
        opt.value = y;
        opt.textContent = y + '年';
        if (y === currentYear) opt.selected = true;
        select.appendChild(opt);
    }
}

async function loadDashboard() {
    const [recipients, inspirations, gifts, reminders, budgetSummary] = await Promise.all([
        api('/recipients'),
        api('/inspirations?converted=false'),
        api('/gifts'),
        api('/calendar/reminders?days=30'),
        api('/budgets/summary')
    ]);

    document.getElementById('stat-recipients').textContent = (recipients || []).length;
    document.getElementById('stat-inspirations').textContent = (inspirations || []).length;
    document.getElementById('stat-gifts').textContent = (gifts || []).length;
    document.getElementById('stat-spent').textContent = formatMoney((budgetSummary || {}).total_spent || 0);

    const upcomingHtml = (reminders || []).slice(0, 8).map(r => {
        let levelClass = 'bg-blue-100 text-blue-600';
        if (r.reminder_level === 'urgent') levelClass = 'bg-red-100 text-red-600';
        else if (r.reminder_level === 'soon') levelClass = 'bg-orange-100 text-orange-600';
        else if (r.reminder_level === 'upcoming') levelClass = 'bg-yellow-100 text-yellow-600';
        
        return `
            <div class="flex justify-between items-center p-3 bg-gray-50 rounded-lg">
                <div>
                    <div class="font-medium">${r.title}</div>
                    <div class="text-sm text-gray-500">${r.name} · ${formatDate(r.date)}</div>
                </div>
                <div class="text-right">
                    <div class="font-bold ${r.has_gift ? 'text-green-600' : 'text-red-600'}">
                        ${r.days_left}天
                    </div>
                    <span class="badge ${levelClass}">${r.has_gift ? '已准备' : '待准备'}</span>
                </div>
            </div>
        `;
    }).join('');
    document.getElementById('upcoming-reminders').innerHTML = upcomingHtml || '<div class="text-gray-500 text-center py-8">暂无即将到来的日期</div>';

    const warningsHtml = ((budgetSummary || {}).warnings || []).map(w => `
        <div class="p-3 rounded-lg ${w.type === 'danger' ? 'bg-red-50 text-red-600' : 'bg-yellow-50 text-yellow-600'}">
            ⚠️ ${w.message}
        </div>
    `).join('');
    document.getElementById('budget-warnings').innerHTML = warningsHtml || '<div class="text-gray-500 text-center py-8">预算一切正常</div>';

    const recentGiftsHtml = (gifts || []).slice(0, 5).map(g => `
        <div class="flex justify-between items-center p-3 bg-gray-50 rounded-lg">
            <div>
                <div class="font-medium">🎁 ${g.name}</div>
                <div class="text-sm text-gray-500">送给 ${g.recipient ? g.recipient.name : '未知'} · ${g.occasion || '无场合'}</div>
            </div>
            <div class="text-right">
                <div class="font-bold text-blue-600">${formatMoney(g.cost)}</div>
                <div class="text-sm text-gray-500">${formatDate(g.purchase_date)}</div>
            </div>
        </div>
    `).join('');
    document.getElementById('recent-gifts').innerHTML = recentGiftsHtml || '<div class="text-gray-500 text-center py-8">暂无送礼记录</div>';
}

async function loadRecipients() {
    const groupFilter = document.getElementById('group-filter').value;
    const search = document.getElementById('recipient-search').value;
    let url = '/recipients';
    const params = [];
    if (groupFilter) params.push(`group_id=${groupFilter}`);
    if (search) params.push(`search=${encodeURIComponent(search)}`);
    if (params.length) url += '?' + params.join('&');

    const recipients = await api(url);
    const html = recipients.map(r => {
        const groupColor = r.group ? r.group.color : '#6B7280';
        const groupName = r.group ? r.group.name : '未分组';
        const nextBirthday = r.birthday ? getNextBirthday(r.birthday) : null;
        const daysToBirthday = nextBirthday ? daysUntil(nextBirthday) : null;
        
        return `
            <div class="bg-white rounded-xl p-6 shadow card">
                <div class="flex justify-between items-start mb-4">
                    <div>
                        <h3 class="text-lg font-bold">${r.name}</h3>
                        <span class="badge" style="background:${groupColor}20;color:${groupColor}">${groupName}</span>
                        ${r.relationship ? `<span class="badge bg-gray-100 text-gray-600 ml-1">${r.relationship}</span>` : ''}
                    </div>
                    <div class="flex gap-2">
                        <button onclick="viewRecipientTimeline(${r.id}, '${r.name}')" class="text-gray-400 hover:text-blue-600" title="查看时间线">📅</button>
                        <button onclick="editRecipient(${r.id})" class="text-gray-400 hover:text-blue-600" title="编辑">✏️</button>
                        <button onclick="deleteRecipient(${r.id})" class="text-gray-400 hover:text-red-600" title="删除">🗑️</button>
                    </div>
                </div>
                ${daysToBirthday !== null ? `
                    <div class="mb-3 p-2 ${daysToBirthday <= 7 ? 'bg-red-50' : 'bg-blue-50'} rounded-lg text-sm">
                        ${daysToBirthday === 0 ? '🎂 今天是TA的生日！' : 
                          daysToBirthday < 0 ? `🎂 生日已过 ${-daysToBirthday} 天` :
                          `🎂 还有 ${daysToBirthday} 天过生日`}
                    </div>
                ` : ''}
                <div class="space-y-2 text-sm text-gray-600">
                    ${r.likes ? `<div>❤️ 喜好: ${r.likes}</div>` : ''}
                    ${r.dislikes ? `<div>🚫 忌好: ${r.dislikes}</div>` : ''}
                    ${r.size ? `<div>📏 尺码: ${r.size}</div>` : ''}
                    ${r.address ? `<div>📍 地址: ${r.address}</div>` : ''}
                    ${r.notes ? `<div>📝 备注: ${r.notes}</div>` : ''}
                </div>
            </div>
        `;
    }).join('');
    document.getElementById('recipients-list').innerHTML = html || '<div class="col-span-full text-gray-500 text-center py-16">暂无收礼人，点击右上角添加</div>';
}

function getNextBirthday(birthdayStr) {
    const bday = new Date(birthdayStr);
    const now = new Date();
    let next = new Date(now.getFullYear(), bday.getMonth(), bday.getDate());
    if (next < now) {
        next = new Date(now.getFullYear() + 1, bday.getMonth(), bday.getDate());
    }
    return next;
}

async function viewRecipientTimeline(id, name) {
    const timeline = await api(`/recipients/${id}/timeline`);
    document.getElementById('timeline-title').textContent = `${name} 的时间线`;
    const html = timeline.map(item => `
        <div class="timeline-item">
            <div class="text-sm text-gray-500">${item.date || '未知日期'}</div>
            <div class="font-medium">${item.type === 'gift' ? '🎁' : '📅'} ${item.title}</div>
            ${item.description ? `<div class="text-sm text-gray-600">${item.description}</div>` : ''}
        </div>
    `).join('');
    document.getElementById('timeline-content').innerHTML = html || '<div class="text-gray-500">暂无记录</div>';
    openModal('timeline-modal');
}

async function editRecipient(id) {
    const r = await api(`/recipients/${id}`);
    document.getElementById('recipient-id').value = r.id;
    document.getElementById('recipient-name').value = r.name;
    document.getElementById('recipient-relationship').value = r.relationship || '';
    document.getElementById('recipient-group').value = r.group_id || '';
    document.getElementById('recipient-birthday').value = r.birthday ? r.birthday.substring(0, 10) : '';
    document.getElementById('recipient-anniversary').value = r.anniversary ? r.anniversary.substring(0, 10) : '';
    document.getElementById('recipient-likes').value = r.likes || '';
    document.getElementById('recipient-dislikes').value = r.dislikes || '';
    document.getElementById('recipient-size').value = r.size || '';
    document.getElementById('recipient-address').value = r.address || '';
    document.getElementById('recipient-notes').value = r.notes || '';
    openModal('recipient-modal');
}

async function deleteRecipient(id) {
    if (!confirm('确定要删除这个收礼人吗？')) return;
    await api(`/recipients/${id}`, { method: 'DELETE' });
    toast('删除成功');
    loadRecipients();
}

async function loadInspirations() {
    const search = document.getElementById('inspiration-search').value;
    const filter = document.getElementById('inspiration-filter').value;
    let url = '/inspirations';
    const params = [];
    if (search) params.push(`search=${encodeURIComponent(search)}`);
    if (filter) params.push(`converted=${filter}`);
    if (params.length) url += '?' + params.join('&');

    const inspirations = await api(url);
    const html = inspirations.map(i => {
        const tags = i.tags ? i.tags.split(',').map(t => `<span class="tag bg-blue-50 text-blue-600">${t.trim()}</span>`).join('') : '';
        const forName = i.for_recipient ? i.for_recipient.name : '通用';
        
        return `
            <div class="bg-white rounded-xl shadow card inspiration-card" draggable="true" data-id="${i.id}">
                ${i.image_url ? `<img src="${i.image_url}" alt="${i.title}" class="w-full h-40 object-cover rounded-t-xl">` : 
                 `<div class="w-full h-40 bg-gradient-to-br from-blue-400 to-purple-500 rounded-t-xl flex items-center justify-center text-white text-4xl">💡</div>`}
                <div class="p-4">
                    <div class="flex justify-between items-start mb-2">
                        <h4 class="font-semibold flex-1">${i.title}</h4>
                        <span class="text-lg font-bold text-green-600 ml-2">${formatMoney(i.price)}</span>
                    </div>
                    <div class="text-sm text-gray-500 mb-2">
                        适合: ${forName} ${i.occasion ? `· ${i.occasion}` : ''}
                    </div>
                    ${tags ? `<div class="mb-2">${tags}</div>` : ''}
                    ${i.is_converted ? '<div class="badge bg-gray-100 text-gray-600 mb-2">已使用</div>' : ''}
                    <div class="flex gap-2 mt-3">
                        ${!i.is_converted ? `<button onclick="openConvertModal(${i.id})" class="flex-1 px-3 py-1 bg-green-600 text-white rounded-lg text-sm hover:bg-green-700">转为礼物</button>` : ''}
                        ${i.product_url ? `<a href="${i.product_url}" target="_blank" class="px-3 py-1 border rounded-lg text-sm hover:bg-gray-100">🔗</a>` : ''}
                        <button onclick="deleteInspiration(${i.id})" class="px-3 py-1 text-red-600 rounded-lg text-sm hover:bg-red-50">🗑️</button>
                    </div>
                </div>
            </div>
        `;
    }).join('');
    document.getElementById('inspirations-list').innerHTML = html || '<div class="col-span-full text-gray-500 text-center py-16">暂无灵感，快去添加吧</div>';

    setupDragAndDrop();
}

function setupDragAndDrop() {
    document.querySelectorAll('.inspiration-card').forEach(card => {
        card.addEventListener('dragstart', (e) => {
            e.dataTransfer.setData('inspirationId', card.dataset.id);
            card.classList.add('dragging');
        });
        card.addEventListener('dragend', (e) => {
            card.classList.remove('dragging');
        });
    });
}

async function deleteInspiration(id) {
    if (!confirm('确定要删除这个灵感吗？')) return;
    await api(`/inspirations/${id}`, { method: 'DELETE' });
    toast('删除成功');
    loadInspirations();
}

async function openConvertModal(id) {
    const i = await api(`/inspirations/${id}`);
    document.getElementById('convert-inspiration-id').value = i.id;
    document.getElementById('convert-preview').innerHTML = `
        <div class="flex gap-4">
            ${i.image_url ? `<img src="${i.image_url}" class="w-20 h-20 object-cover rounded-lg">` : ''}
            <div>
                <div class="font-semibold">${i.title}</div>
                <div class="text-green-600 font-bold">${formatMoney(i.price)}</div>
            </div>
        </div>
    `;
    if (i.for_recipient_id) {
        document.getElementById('convert-recipient').value = i.for_recipient_id;
    }
    if (i.occasion) {
        document.getElementById('convert-occasion').value = i.occasion;
    }
    openModal('convert-modal');
}

async function scrapeURL() {
    const url = document.getElementById('scrape-url').value;
    if (!url) {
        toast('请输入商品链接', 'error');
        return;
    }
    try {
        const result = await api('/inspirations/scrape', { 
            method: 'POST', 
            body: { url } 
        });
        scrapeData = result;
        document.getElementById('scrape-preview').innerHTML = `
            ${result.image_url ? `<img src="${result.image_url}" class="w-full h-40 object-cover rounded-lg mb-3" onerror="this.style.display='none'">` : ''}
            <div class="font-semibold">${result.title}</div>
            <div class="text-green-600 font-bold text-lg mt-1">${formatMoney(result.price)}</div>
        `;
        document.getElementById('scrape-result').classList.remove('hidden');
    } catch (e) {
        toast('抓取失败，请手动填写', 'error');
    }
}

async function createInspirationFromScrape() {
    if (!scrapeData) return;
    try {
        const inspiration = await api('/inspirations', {
            method: 'POST',
            body: {
                title: scrapeData.title,
                price: scrapeData.price,
                image_url: scrapeData.image_url,
                product_url: document.getElementById('scrape-url').value
            }
        });
        toast('已添加到灵感池');
        closeModal('scrape-modal');
        loadInspirations();
        scrapeData = null;
    } catch (e) {
        console.error(e);
    }
}

async function loadGifts() {
    const recipientFilter = document.getElementById('gift-recipient-filter').value;
    const feedbackFilter = document.getElementById('gift-feedback-filter').value;
    let url = '/gifts';
    const params = [];
    if (recipientFilter) params.push(`recipient_id=${recipientFilter}`);
    if (feedbackFilter) params.push(`feedback=${feedbackFilter}`);
    if (params.length) url += '?' + params.join('&');

    const gifts = await api(url);
    const html = gifts.map(g => {
        const feedbackEmoji = g.feedback === '喜欢' ? '😊' : g.feedback === '一般' ? '😐' : g.feedback === '用不上' ? '😅' : '';
        return `
            <tr class="border-t hover:bg-gray-50">
                <td class="px-6 py-4">
                    <div class="font-medium">${g.name}</div>
                    ${g.notes ? `<div class="text-sm text-gray-500">${g.notes}</div>` : ''}
                </td>
                <td class="px-6 py-4">${g.recipient ? g.recipient.name : '未知'}</td>
                <td class="px-6 py-4">${g.occasion || '-'}</td>
                <td class="px-6 py-4 font-semibold text-blue-600">${formatMoney(g.cost)}</td>
                <td class="px-6 py-4 text-gray-500">${formatDate(g.purchase_date)}</td>
                <td class="px-6 py-4">${feedbackEmoji} ${g.feedback || '-'}</td>
                <td class="px-6 py-4">
                    <div class="flex gap-2">
                        <button onclick="editGift(${g.id})" class="text-blue-600 hover:underline">编辑</button>
                        <button onclick="deleteGift(${g.id})" class="text-red-600 hover:underline">删除</button>
                    </div>
                </td>
            </tr>
        `;
    }).join('');
    document.getElementById('gifts-table').innerHTML = html || '<tr><td colspan="7" class="px-6 py-16 text-center text-gray-500">暂无礼物记录</td></tr>';
}

async function editGift(id) {
    const g = await api(`/gifts/${id}`);
    document.getElementById('gift-id').value = g.id;
    document.getElementById('gift-name').value = g.name;
    document.getElementById('gift-recipient').value = g.recipient_id;
    document.getElementById('gift-occasion').value = g.occasion || '';
    document.getElementById('gift-cost').value = g.cost;
    document.getElementById('gift-channel').value = g.channel || '';
    document.getElementById('gift-purchase-date').value = g.purchase_date ? g.purchase_date.substring(0, 10) : '';
    document.getElementById('gift-occasion-date').value = g.occasion_date ? g.occasion_date.substring(0, 10) : '';
    document.getElementById('gift-delivered').value = g.is_delivered ? 'true' : 'false';
    document.getElementById('gift-feedback').value = g.feedback || '';
    document.getElementById('gift-notes').value = g.notes || '';
    openModal('gift-modal');
}

async function deleteGift(id) {
    if (!confirm('确定要删除这条礼物记录吗？')) return;
    await api(`/gifts/${id}`, { method: 'DELETE' });
    toast('删除成功');
    loadGifts();
    loadGiftHistory();
}

async function loadGiftHistory() {
    const history = await api('/gifts/history');
    const html = history.map(yearData => `
        <div class="bg-white rounded-xl p-6 shadow">
            <div class="flex justify-between items-center mb-4">
                <h4 class="text-lg font-bold">${yearData.year}年</h4>
                <div class="text-sm">
                    <span class="font-semibold text-blue-600">${yearData.count}份礼物</span>
                    <span class="mx-2 text-gray-300">|</span>
                    <span class="font-semibold text-green-600">共${formatMoney(yearData.total)}</span>
                </div>
            </div>
            <div class="space-y-3">
                ${yearData.by_person.map(p => `
                    <div class="flex justify-between items-center p-3 bg-gray-50 rounded-lg">
                        <div class="flex items-center gap-3">
                            <div class="w-10 h-10 rounded-full bg-blue-100 flex items-center justify-center text-blue-600 font-bold">
                                ${p.recipient_name.charAt(0)}
                            </div>
                            <div>
                                <div class="font-medium">${p.recipient_name}</div>
                                <div class="text-sm text-gray-500">${p.count}份礼物</div>
                            </div>
                        </div>
                        <div class="font-bold text-blue-600">${formatMoney(p.total)}</div>
                    </div>
                `).join('')}
            </div>
        </div>
    `).join('');
    document.getElementById('gift-history').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无历史记录</div>';
}

async function loadCalendar() {
    const year = currentMonth.getFullYear();
    const month = currentMonth.getMonth();
    document.getElementById('calendar-title').textContent = `${year}年${month + 1}月`;

    const startDate = new Date(year, month, 1);
    const endDate = new Date(year, month + 1, 0);
    
    const events = await api(`/calendar/events?start=${startDate.toISOString().split('T')[0]}&end=${endDate.toISOString().split('T')[0]}`);
    
    const firstDay = startDate.getDay();
    const daysInMonth = endDate.getDate();
    const prevMonthDays = new Date(year, month, 0).getDate();
    
    const today = new Date();
    today.setHours(0, 0, 0, 0);
    
    let html = '';
    
    for (let i = firstDay - 1; i >= 0; i--) {
        const day = prevMonthDays - i;
        html += `<div class="calendar-day other-month"><div class="text-gray-400 text-sm">${day}</div></div>`;
    }
    
    for (let day = 1; day <= daysInMonth; day++) {
        const dateStr = `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
        const currentDate = new Date(year, month, day);
        const dayEvents = events.filter(e => new Date(e.date).toDateString() === currentDate.toDateString());
        const isToday = currentDate.toDateString() === today.toDateString();
        const hasUrgent = dayEvents.some(e => e.urgent);
        
        let eventsHtml = '';
        if (dayEvents.length > 0) {
            eventsHtml = dayEvents.slice(0, 3).map(e => `
                <div class="text-xs truncate mb-1" style="color:${e.color}">
                    <span class="event-dot" style="background:${e.color}"></span>
                    ${e.title}
                </div>
            `).join('');
            if (dayEvents.length > 3) {
                eventsHtml += `<div class="text-xs text-gray-500">+${dayEvents.length - 3}更多</div>`;
            }
        }
        
        html += `
            <div class="calendar-day ${isToday ? 'today' : ''} ${hasUrgent ? 'urgent' : ''}" 
                 data-date="${dateStr}" ondrop="handleDrop(event, '${dateStr}')" ondragover="handleDragOver(event)">
                <div class="font-medium ${isToday ? 'text-blue-600' : ''}">${day}</div>
                ${eventsHtml}
            </div>
        `;
    }
    
    const remaining = 42 - (firstDay + daysInMonth);
    for (let day = 1; day <= remaining; day++) {
        html += `<div class="calendar-day other-month"><div class="text-gray-400 text-sm">${day}</div></div>`;
    }
    
    document.getElementById('calendar-grid').innerHTML = html;
}

function changeMonth(delta) {
    currentMonth = new Date(currentMonth.getFullYear(), currentMonth.getMonth() + delta, 1);
    loadCalendar();
}

function handleDragOver(e) {
    e.preventDefault();
    e.currentTarget.classList.add('drag-over');
    e.currentTarget.addEventListener('dragleave', () => {
        e.currentTarget.classList.remove('drag-over');
    }, { once: true });
}

async function handleDrop(e, date) {
    e.preventDefault();
    e.currentTarget.classList.remove('drag-over');
    
    const inspirationId = e.dataTransfer.getData('inspirationId');
    if (!inspirationId) return;
    
    const recipientSelect = document.getElementById('inspiration-recipient');
    const defaultRecipient = recipientSelect ? recipientSelect.value : null;
    
    const recipients = await api('/recipients');
    if (recipients.length === 0) {
        toast('请先添加收礼人', 'error');
        return;
    }
    
    if (!defaultRecipient) {
        const r = recipients[0];
        if (confirm(`确定要将灵感预约到 ${date} 送给 ${r.name} 吗？`)) {
            await api('/calendar/schedule', {
                method: 'POST',
                body: {
                    inspiration_id: parseInt(inspirationId),
                    recipient_id: r.id,
                    scheduled_date: date,
                    occasion: '生日'
                }
            });
            toast('预约成功');
            loadCalendar();
            loadInspirations();
        }
    }
}

async function loadCalendarStats() {
    const period = document.getElementById('stats-period').value;
    const stats = await api(`/calendar/stats?period=${period}`);
    
    document.getElementById('stat-gift-count').textContent = stats.gift_count || 0;
    document.getElementById('stat-total-spent').textContent = formatMoney(stats.total_spent || 0);
    document.getElementById('stat-recipient-count').textContent = stats.recipient_count || 0;
    document.getElementById('stat-unprepared').textContent = stats.unprepared_count || 0;
}

async function loadBudgetSummary() {
    const year = document.getElementById('budget-year').value;
    const summary = await api(`/budgets/summary?year=${year}`);
    
    document.getElementById('budget-spent').textContent = formatMoney(summary.total_spent || 0);
    document.getElementById('budget-total').textContent = formatMoney(summary.total_budget || 0);
    document.getElementById('budget-remaining').textContent = formatMoney(summary.remaining || 0);
    
    const percentage = summary.percentage || 0;
    const progressBar = document.getElementById('budget-progress');
    progressBar.style.width = Math.min(percentage, 100) + '%';
    
    if (summary.over_budget) {
        progressBar.classList.remove('bg-blue-600');
        progressBar.classList.add('bg-red-600');
        document.getElementById('budget-status').textContent = '已超支';
        document.getElementById('budget-status').className = 'badge bg-red-100 text-red-600';
    } else if (percentage >= 80) {
        progressBar.classList.remove('bg-blue-600', 'bg-red-600');
        progressBar.classList.add('bg-yellow-600');
        document.getElementById('budget-status').textContent = '接近预算';
        document.getElementById('budget-status').className = 'badge bg-yellow-100 text-yellow-600';
    } else {
        progressBar.classList.remove('bg-yellow-600', 'bg-red-600');
        progressBar.classList.add('bg-blue-600');
        document.getElementById('budget-status').textContent = '正常';
        document.getElementById('budget-status').className = 'badge bg-blue-100 text-blue-600';
    }
    
    const warningsHtml = (summary.warnings || []).map(w => `
        <div class="p-3 rounded-lg ${w.type === 'danger' ? 'bg-red-50 text-red-600' : 'bg-yellow-50 text-yellow-600'}">
            ⚠️ ${w.message}
        </div>
    `).join('');
    document.getElementById('budget-warnings-list').innerHTML = warningsHtml;
}

async function loadBudgets() {
    const year = document.getElementById('budget-year').value;
    const budgets = await api(`/budgets?year=${year}`);
    
    const html = budgets.map(b => {
        const percentage = b.amount > 0 ? (b.spent / b.amount) * 100 : 0;
        const name = b.recipient ? b.recipient.name : '全局';
        const occasion = b.occasion || '全年';
        
        let colorClass = 'bg-blue-600';
        if (b.over_budget) colorClass = 'bg-red-600';
        else if (percentage >= 80) colorClass = 'bg-yellow-600';
        
        return `
            <tr class="border-t">
                <td class="px-6 py-4 font-medium">${name}</td>
                <td class="px-6 py-4">${occasion}</td>
                <td class="px-6 py-4">${formatMoney(b.amount)}</td>
                <td class="px-6 py-4 ${b.over_budget ? 'text-red-600 font-semibold' : ''}">${formatMoney(b.spent)}</td>
                <td class="px-6 py-4">
                    <div class="flex items-center gap-2">
                        <div class="flex-1 bg-gray-200 rounded-full h-2">
                            <div class="${colorClass} h-2 rounded-full" style="width:${Math.min(percentage, 100)}%"></div>
                        </div>
                        <span class="text-sm font-medium">${percentage.toFixed(0)}%</span>
                    </div>
                </td>
                <td class="px-6 py-4">
                    <button onclick="deleteBudget(${b.id})" class="text-red-600 hover:underline">删除</button>
                </td>
            </tr>
        `;
    }).join('');
    document.getElementById('budgets-table').innerHTML = html || '<tr><td colspan="6" class="px-6 py-16 text-center text-gray-500">暂无预算设置</td></tr>';
}

async function deleteBudget(id) {
    if (!confirm('确定要删除这个预算吗？')) return;
    await api(`/budgets/${id}`, { method: 'DELETE' });
    toast('删除成功');
    loadBudgetSummary();
    loadBudgets();
}

async function loadReceivedGifts() {
    const gifts = await api('/received');
    const html = gifts.map(g => `
        <div class="p-4 bg-gray-50 rounded-lg">
            <div class="flex justify-between items-start">
                <div>
                    <div class="font-semibold">🎁 ${g.gift_name}</div>
                    <div class="text-sm text-gray-500">来自 ${g.from_name} · ${formatDate(g.date)}</div>
                    ${g.occasion ? `<div class="text-sm text-gray-500">场合: ${g.occasion}</div>` : ''}
                    ${g.estimated_value ? `<div class="text-sm text-gray-500">预估价值: ${formatMoney(g.estimated_value)}</div>` : ''}
                </div>
                <div class="flex gap-1">
                    <span class="badge ${g.is_returned ? 'bg-green-100 text-green-600' : 'bg-yellow-100 text-yellow-600'}">
                        ${g.is_returned ? '已回礼' : '待回礼'}
                    </span>
                </div>
            </div>
            ${g.notes ? `<div class="mt-2 text-sm text-gray-600">${g.notes}</div>` : ''}
            <div class="mt-3 flex gap-2">
                <button onclick="completeReturn(${g.return_todo_id}, ${g.id})" class="text-sm text-blue-600 hover:underline">标记已回礼</button>
                <button onclick="deleteReceivedGift(${g.id})" class="text-sm text-red-600 hover:underline">删除</button>
            </div>
        </div>
    `).join('');
    document.getElementById('received-list').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无收到的礼物</div>';
}

async function completeReturn(todoId, giftId) {
    if (!confirm('确定标记为已回礼吗？')) return;
    await api(`/returns/${todoId}/complete`, {
        method: 'POST',
        body: { gift_id: giftId }
    });
    toast('已标记回礼');
    loadReceivedGifts();
    loadReturnTodos();
}

async function deleteReceivedGift(id) {
    if (!confirm('确定要删除这条记录吗？')) return;
    await api(`/received/${id}`, { method: 'DELETE' });
    toast('删除成功');
    loadReceivedGifts();
    loadReturnTodos();
}

async function loadReturnTodos() {
    const todos = await api('/returns?completed=false');
    const html = todos.map(t => {
        const daysLeft = daysUntil(t.due_date);
        let levelClass = 'bg-blue-100 text-blue-600';
        if (daysLeft < 0) levelClass = 'bg-red-100 text-red-600';
        else if (daysLeft <= 7) levelClass = 'bg-orange-100 text-orange-600';
        
        return `
            <div class="p-4 bg-gray-50 rounded-lg">
                <div class="flex justify-between items-start">
                    <div>
                        <div class="font-semibold">回礼: ${t.received_gift ? t.received_gift.gift_name : ''}</div>
                        <div class="text-sm text-gray-500">来自 ${t.received_gift ? t.received_gift.from_name : ''}</div>
                    </div>
                    <span class="badge ${levelClass}">
                        ${daysLeft < 0 ? `逾期${-daysLeft}天` : `还剩${daysLeft}天`}
                    </span>
                </div>
                <div class="mt-3">
                    <button onclick="completeReturnTodo(${t.id})" class="w-full px-4 py-2 bg-green-600 text-white rounded-lg text-sm hover:bg-green-700">
                        完成回礼
                    </button>
                </div>
            </div>
        `;
    }).join('');
    document.getElementById('returns-list').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无回礼待办</div>';
}

async function completeReturnTodo(todoId) {
    if (!confirm('确定完成回礼吗？')) return;
    await api(`/returns/${todoId}/complete`, { method: 'POST' });
    toast('已完成回礼');
    loadReturnTodos();
}

async function loadThankYouTemplates() {
    thankYouTemplates = await api('/thanks/templates');
    const select = document.getElementById('thank-template');
    select.innerHTML = thankYouTemplates.map(t => `<option value="${t.id}">${t.name}</option>`).join('');
}

function previewThankYou() {
    const templateId = document.getElementById('thank-template').value;
    const recipient = document.getElementById('thank-recipient').value;
    const gift = document.getElementById('thank-gift').value;
    
    const template = thankYouTemplates.find(t => t.id == templateId);
    if (!template) return;
    
    let content = template.content;
    if (recipient) content = content.replace(/\{name\}/g, recipient);
    if (gift) content = content.replace(/\{gift\}/g, gift);
    
    document.getElementById('thank-preview').textContent = content;
}

async function generateThankYou() {
    const templateId = document.getElementById('thank-template').value;
    const recipient = document.getElementById('thank-recipient').value;
    const gift = document.getElementById('thank-gift').value;
    
    if (!recipient || !gift) {
        toast('请填写收礼人和礼物名称', 'error');
        return;
    }
    
    try {
        const result = await api('/thanks/generate', {
            method: 'POST',
            body: {
                template_id: parseInt(templateId),
                recipient,
                gift_name: gift
            }
        });
        
        document.getElementById('thank-preview').textContent = result.content;
        
        if (result.image_url) {
            document.getElementById('thank-image').src = result.image_url;
            document.getElementById('thank-image-container').classList.remove('hidden');
        }
        toast('感谢卡生成成功！');
    } catch (e) {
        console.error(e);
    }
}

async function loadBalanceSheet() {
    const year = document.getElementById('balance-year').value;
    const sheet = await api(`/balance?year=${year}`);
    
    document.getElementById('balance-given').textContent = formatMoney(sheet.total_given || 0);
    document.getElementById('balance-received').textContent = formatMoney(sheet.total_received || 0);
    document.getElementById('balance-given-count').textContent = (sheet.given_count || 0) + ' 份礼物';
    document.getElementById('balance-received-count').textContent = (sheet.received_count || 0) + ' 份礼物';
    
    const net = sheet.balance || 0;
    const netEl = document.getElementById('balance-net');
    netEl.textContent = (net >= 0 ? '+' : '') + formatMoney(net);
    netEl.className = 'text-3xl font-bold ' + (net >= 0 ? 'text-blue-600' : 'text-red-600');
    
    const statusEl = document.getElementById('balance-status-text');
    statusEl.textContent = sheet.balance_status || '收支平衡';
    statusEl.className = 'text-gray-500';
    
    const warningsHtml = (sheet.warnings || []).map(w => `
        <div class="p-3 rounded-lg bg-yellow-50 text-yellow-600">
            ⚠️ ${w}
        </div>
    `).join('');
    document.getElementById('balance-warnings').innerHTML = warningsHtml;
    
    const html = (sheet.by_person || []).map(p => {
        const diff = p.balance || 0;
        const totalCount = (p.given_count || 0) + (p.received_count || 0);
        return `
            <tr class="border-t">
                <td class="px-6 py-4 font-medium">${p.name}</td>
                <td class="px-6 py-4 text-gray-500">${p.relationship || '-'}</td>
                <td class="px-6 py-4 text-right">${formatMoney(p.given)}</td>
                <td class="px-6 py-4 text-right">${formatMoney(p.received)}</td>
                <td class="px-6 py-4 text-right font-semibold ${diff >= 0 ? 'text-blue-600' : 'text-red-600'}">
                    ${diff >= 0 ? '+' : ''}${formatMoney(diff)}
                </td>
                <td class="px-6 py-4 text-center">${totalCount}</td>
            </tr>
        `;
    }).join('');
    document.getElementById('balance-table').innerHTML = html || '<tr><td colspan="6" class="px-6 py-16 text-center text-gray-500">暂无往来记录</td></tr>';
}

async function loadRecommendations() {
    const recipient = document.getElementById('rec-recipient').value;
    const occasion = document.getElementById('rec-occasion').value;
    const minPrice = document.getElementById('rec-min-price').value;
    const maxPrice = document.getElementById('rec-max-price').value;
    
    let url = '/search/recommendations?';
    const params = [];
    if (recipient) params.push(`recipient_id=${recipient}`);
    if (occasion) params.push(`occasion=${occasion}`);
    if (minPrice) params.push(`min_price=${minPrice}`);
    if (maxPrice) params.push(`max_price=${maxPrice}`);
    url += params.join('&');
    
    const recommendations = await api(url);
    const html = recommendations.map(r => `
        <div class="bg-gray-50 rounded-lg p-4 card">
            ${r.image_url ? `<img src="${r.image_url}" class="w-full h-32 object-cover rounded-lg mb-3" onerror="this.style.display='none'">` : ''}
            <div class="font-semibold mb-1">${r.title}</div>
            <div class="text-green-600 font-bold mb-2">${formatMoney(r.price)}</div>
            <div class="text-xs text-gray-500 mb-2">匹配度: ${r.match_score}%</div>
            <div class="text-xs text-blue-600 bg-blue-50 px-2 py-1 rounded">${r.match_reason || '智能推荐'}</div>
            ${r.for_recipient ? `<div class="text-xs text-gray-500 mt-2">适合: ${r.for_recipient}</div>` : ''}
            <button onclick="openConvertModal(${r.inspiration_id})" class="w-full mt-3 px-4 py-2 bg-blue-600 text-white rounded-lg text-sm hover:bg-blue-700">
                转为礼物
            </button>
        </div>
    `).join('');
    document.getElementById('recommendations-list').innerHTML = html || '<div class="col-span-full text-gray-500 text-center py-8">暂无推荐，可以先添加一些灵感</div>';
}

async function doSearch() {
    const keyword = document.getElementById('global-search').value;
    const type = document.getElementById('search-type').value;
    
    if (!keyword) {
        document.getElementById('search-results').innerHTML = '';
        return;
    }
    
    let url = `/search/${type}?q=${encodeURIComponent(keyword)}`;
    const results = await api(url);
    
    let html = '';
    if (type === 'inspirations') {
        html = results.map(r => `
            <div class="p-4 bg-gray-50 rounded-lg flex items-center gap-4">
                ${r.image_url ? `<img src="${r.image_url}" class="w-16 h-16 object-cover rounded-lg" onerror="this.style.display='none'">` : ''}
                <div class="flex-1">
                    <div class="font-semibold">${r.title}</div>
                    <div class="text-sm text-gray-500">${r.for_recipient ? `适合: ${r.for_recipient.name}` : ''}</div>
                </div>
                <div class="text-green-600 font-bold">${formatMoney(r.price)}</div>
            </div>
        `).join('');
    } else {
        html = results.map(r => `
            <div class="p-4 bg-gray-50 rounded-lg flex items-center gap-4">
                <div class="flex-1">
                    <div class="font-semibold">🎁 ${r.name}</div>
                    <div class="text-sm text-gray-500">送给 ${r.recipient ? r.recipient.name : '未知'} · ${r.occasion || '无场合'}</div>
                </div>
                <div class="text-right">
                    <div class="font-bold text-blue-600">${formatMoney(r.cost)}</div>
                    <div class="text-sm text-gray-500">${formatDate(r.purchase_date)}</div>
                </div>
            </div>
        `).join('');
    }
    
    document.getElementById('search-results').innerHTML = html || '<div class="text-gray-500 text-center py-8">没有找到相关结果</div>';
}

async function loadGuides() {
    const guides = await api('/social/guides');
    const html = guides.map(g => `
        <div class="p-4 border rounded-lg hover:bg-gray-50 cursor-pointer" onclick="viewGuide(${g.id})">
            <h4 class="font-semibold mb-1">${g.title}</h4>
            <div class="text-sm text-gray-500 mb-2">${g.author || 'GiftHunt'}</div>
            ${g.tags ? `<div>${g.tags.split(',').map(t => `<span class="tag bg-blue-50 text-blue-600">${t.trim()}</span>`).join('')}</div>` : ''}
        </div>
    `).join('');
    document.getElementById('guides-list').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无攻略文章</div>';
}

async function viewGuide(id) {
    const guide = await api(`/social/guides/${id}`);
    document.getElementById('guide-content').innerHTML = marked.parse(guide.content);
    openModal('guide-modal');
}

async function loadFeed() {
    const feed = await api('/social/feed');
    const html = feed.map(f => `
        <div class="p-4 bg-gray-50 rounded-lg">
            <div class="flex justify-between items-start mb-2">
                <div class="font-medium">${f.is_anonymous ? '🎭 匿名用户' : f.author || '用户'}</div>
                <div class="text-sm text-gray-500">${formatDate(f.created_at)}</div>
            </div>
            <div class="text-gray-700 mb-2">${f.content}</div>
            ${f.tags ? `<div>${f.tags.split(',').map(t => `<span class="tag bg-gray-200 text-gray-600">#${t.trim()}</span>`).join('')}</div>` : ''}
        </div>
    `).join('');
    document.getElementById('feed-list').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无动态，快来发布第一条吧</div>';
}

async function loadCollabs() {
    const collabs = await api('/social/collaborations');
    const html = collabs.map(c => {
        const percentage = c.target_amount > 0 ? (c.current_amount / c.target_amount) * 100 : 0;
        return `
            <div class="p-4 bg-gray-50 rounded-lg">
                <div class="font-semibold mb-1">${c.title}</div>
                <div class="text-sm text-gray-500 mb-2">统筹: ${c.organizer}</div>
                <div class="flex justify-between text-sm mb-1">
                    <span>已筹 ${formatMoney(c.current_amount)}</span>
                    <span>目标 ${formatMoney(c.target_amount)}</span>
                </div>
                <div class="w-full bg-gray-200 rounded-full h-2 mb-3">
                    <div class="bg-green-600 h-2 rounded-full" style="width:${Math.min(percentage, 100)}%"></div>
                </div>
                <div class="flex gap-2">
                    <button onclick="openContributeModal(${c.id})" class="flex-1 px-3 py-1 bg-green-600 text-white rounded-lg text-sm hover:bg-green-700">
                        参与凑钱
                    </button>
                    <span class="badge ${c.status === 'funded' ? 'bg-green-100 text-green-600' : 'bg-yellow-100 text-yellow-600'}">
                        ${c.status === 'funded' ? '已达标' : '筹集中'}
                    </span>
                </div>
            </div>
        `;
    }).join('');
    document.getElementById('collabs-list').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无协作送礼</div>';
}

function openContributeModal(collabId) {
    document.getElementById('contribute-collab-id').value = collabId;
    openModal('contribute-modal');
}

async function loadShares() {
    const shares = await api('/social/shares');
    const html = shares.map(s => `
        <div class="p-4 bg-gray-50 rounded-lg">
            <div class="font-semibold mb-1">${s.inspiration ? s.inspiration.title : '分享的灵感'}</div>
            <div class="text-sm text-gray-500">分享给: ${s.shared_with || '好友'}</div>
            ${s.message ? `<div class="text-sm text-gray-600 mt-1">"${s.message}"</div>` : ''}
        </div>
    `).join('');
    document.getElementById('shares-list').innerHTML = html || '<div class="text-gray-500 text-center py-8">暂无共享灵感</div>';
}

document.getElementById('recipient-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('recipient-id').value;
    const data = {
        name: document.getElementById('recipient-name').value,
        relationship: document.getElementById('recipient-relationship').value,
        group_id: document.getElementById('recipient-group').value || null,
        birthday: document.getElementById('recipient-birthday').value || null,
        anniversary: document.getElementById('recipient-anniversary').value || null,
        likes: document.getElementById('recipient-likes').value,
        dislikes: document.getElementById('recipient-dislikes').value,
        size: document.getElementById('recipient-size').value,
        address: document.getElementById('recipient-address').value,
        notes: document.getElementById('recipient-notes').value
    };
    
    if (id) {
        await api(`/recipients/${id}`, { method: 'PUT', body: data });
    } else {
        await api('/recipients', { method: 'POST', body: data });
    }
    
    toast(id ? '更新成功' : '添加成功');
    closeModal('recipient-modal');
    loadRecipients();
    loadDashboard();
});

document.getElementById('inspiration-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('inspiration-id').value;
    const data = {
        title: document.getElementById('inspiration-title').value,
        price: parseFloat(document.getElementById('inspiration-price').value) || 0,
        product_url: document.getElementById('inspiration-url').value,
        image_url: document.getElementById('inspiration-image').value,
        for_recipient_id: document.getElementById('inspiration-recipient').value || null,
        occasion: document.getElementById('inspiration-occasion').value,
        tags: document.getElementById('inspiration-tags').value,
        notes: document.getElementById('inspiration-notes').value
    };
    
    if (id) {
        await api(`/inspirations/${id}`, { method: 'PUT', body: data });
    } else {
        await api('/inspirations', { method: 'POST', body: data });
    }
    
    toast(id ? '更新成功' : '添加成功');
    closeModal('inspiration-modal');
    loadInspirations();
    loadDashboard();
});

document.getElementById('gift-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('gift-id').value;
    const data = {
        name: document.getElementById('gift-name').value,
        recipient_id: parseInt(document.getElementById('gift-recipient').value),
        occasion: document.getElementById('gift-occasion').value,
        cost: parseFloat(document.getElementById('gift-cost').value),
        channel: document.getElementById('gift-channel').value,
        purchase_date: document.getElementById('gift-purchase-date').value || null,
        occasion_date: document.getElementById('gift-occasion-date').value || null,
        is_delivered: document.getElementById('gift-delivered').value === 'true',
        feedback: document.getElementById('gift-feedback').value,
        notes: document.getElementById('gift-notes').value
    };
    
    if (id) {
        await api(`/gifts/${id}`, { method: 'PUT', body: data });
    } else {
        await api('/gifts', { method: 'POST', body: data });
    }
    
    toast(id ? '更新成功' : '添加成功');
    closeModal('gift-modal');
    loadGifts();
    loadGiftHistory();
    loadBudgetSummary();
    loadBudgets();
    loadDashboard();
});

document.getElementById('convert-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('convert-inspiration-id').value;
    const data = {
        recipient_id: parseInt(document.getElementById('convert-recipient').value),
        occasion: document.getElementById('convert-occasion').value,
        occasion_date: document.getElementById('convert-date').value || null,
        channel: document.getElementById('convert-channel').value
    };
    
    await api(`/inspirations/${id}/convert`, { method: 'POST', body: data });
    toast('已转为礼物记录');
    closeModal('convert-modal');
    loadInspirations();
    loadGifts();
    loadGiftHistory();
    loadBudgetSummary();
    loadDashboard();
});

document.getElementById('budget-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const id = document.getElementById('budget-id').value;
    const data = {
        recipient_id: document.getElementById('budget-recipient').value || null,
        year: parseInt(document.getElementById('budget-year-input').value) || new Date().getFullYear(),
        occasion: document.getElementById('budget-occasion').value,
        amount: parseFloat(document.getElementById('budget-amount').value)
    };
    
    if (id) {
        await api(`/budgets/${id}`, { method: 'PUT', body: data });
    } else {
        await api('/budgets', { method: 'POST', body: data });
    }
    
    toast(id ? '更新成功' : '设置成功');
    closeModal('budget-modal');
    loadBudgetSummary();
    loadBudgets();
    loadDashboard();
});

document.getElementById('received-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const data = {
        from_name: document.getElementById('received-from').value,
        gift_name: document.getElementById('received-gift').value,
        occasion: document.getElementById('received-occasion').value,
        date: document.getElementById('received-date').value || new Date().toISOString().split('T')[0],
        estimated_value: parseFloat(document.getElementById('received-value').value) || 0,
        notes: document.getElementById('received-notes').value
    };
    
    await api('/received', { method: 'POST', body: data });
    toast('记录成功');
    closeModal('received-modal');
    loadReceivedGifts();
    loadReturnTodos();
    loadBalanceSheet();
});

document.getElementById('feed-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const data = {
        content: document.getElementById('feed-content').value,
        author: document.getElementById('feed-anonymous').checked ? '' : '我',
        is_anonymous: document.getElementById('feed-anonymous').checked,
        tags: document.getElementById('feed-tags').value
    };
    
    await api('/social/feed', { method: 'POST', body: data });
    toast('发布成功');
    closeModal('feed-modal');
    loadFeed();
});

document.getElementById('collab-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const data = {
        title: document.getElementById('collab-title').value,
        recipient_id: parseInt(document.getElementById('collab-recipient').value),
        organizer: document.getElementById('collab-organizer').value || '我',
        target_amount: parseFloat(document.getElementById('collab-target').value),
        due_date: document.getElementById('collab-duedate').value || null
    };
    
    await api('/social/collaborations', { method: 'POST', body: data });
    toast('发起成功');
    closeModal('collab-modal');
    loadCollabs();
});

document.getElementById('contribute-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const collabId = document.getElementById('contribute-collab-id').value;
    const data = {
        contributor: document.getElementById('contribute-name').value,
        amount: parseFloat(document.getElementById('contribute-amount').value),
        notes: document.getElementById('contribute-notes').value
    };
    
    await api(`/social/collaborations/${collabId}/contribute`, { method: 'POST', body: data });
    toast('出资成功');
    closeModal('contribute-modal');
    loadCollabs();
});

window.addEventListener('DOMContentLoaded', () => {
    document.getElementById('budget-year-input').value = new Date().getFullYear();
    document.getElementById('received-date').value = new Date().toISOString().split('T')[0];
    loadTabData('dashboard');
});
