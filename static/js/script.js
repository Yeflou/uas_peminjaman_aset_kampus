// General utility functions for Sistem Peminjaman Aset Kampus

// Check if user is authenticated
function checkAuth() {
    const token = localStorage.getItem('token');
    const role = localStorage.getItem('role');

    if (!token) {
        window.location.href = '/login';
        return false;
    }

    return { token, role };
}

// Show loading spinner
function showLoading() {
    const spinner = document.createElement('div');
    spinner.className = 'd-flex justify-content-center my-3';
    spinner.id = 'loadingSpinner';
    spinner.innerHTML = '<div class="spinner-border text-primary" role="status"><span class="visually-hidden">Loading...</span></div>';
    return spinner;
}

// Hide loading spinner
function hideLoading() {
    const spinner = document.getElementById('loadingSpinner');
    if (spinner) {
        spinner.remove();
    }
}

// Show alert message
function showAlert(message, type = 'info') {
    const alertDiv = document.createElement('div');
    alertDiv.className = `alert alert-${type} alert-dismissible fade show`;
    alertDiv.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;

    // Insert at top of container
    const container = document.querySelector('.container');
    container.insertBefore(alertDiv, container.firstChild);

    // Auto dismiss after 5 seconds
    setTimeout(() => {
        if (alertDiv.parentNode) {
            alertDiv.remove();
        }
    }, 5000);
}

// Format date for display
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('id-ID', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
    });
}

// Format date and time for display
function formatDateTime(dateString) {
    const date = new Date(dateString);
    return date.toLocaleString('id-ID', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    });
}

// API request helper
async function apiRequest(url, options = {}) {
    const defaultOptions = {
        headers: {
            'Content-Type': 'application/json',
        }
    };

    // Add auth token if available
    const token = localStorage.getItem('token');
    if (token) {
        defaultOptions.headers['Authorization'] = `Bearer ${token}`;
    }

    const mergedOptions = { ...defaultOptions, ...options };
    if (mergedOptions.body && typeof mergedOptions.body === 'object') {
        mergedOptions.body = JSON.stringify(mergedOptions.body);
    }

    const response = await fetch(url, mergedOptions);

    if (response.status === 401) {
        // Unauthorized - redirect to login
        localStorage.removeItem('token');
        localStorage.removeItem('role');
        window.location.href = '/login';
        throw new Error('Unauthorized');
    }

    return response;
}

// Logout function
function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('role');
    window.location.href = '/login';
}

// Check admin role
function isAdmin() {
    return localStorage.getItem('role') === 'admin';
}

// Update notification count
async function updateNotificationCount() {
    try {
        const response = await apiRequest('/api/notifications/unread-count');
        const result = await response.json();

        const count = result.count;
        const badge = document.getElementById('notificationBadge');

        if (badge) {
            if (count > 0) {
                badge.textContent = count > 99 ? '99+' : count;
                badge.style.display = 'inline-block';
            } else {
                badge.style.display = 'none';
            }
        }
    } catch (error) {
        console.error('Error updating notification count:', error);
    }
}

// Auth functions
async function handleLogin(event) {
    event.preventDefault();

    const username = document.getElementById('username').value;
    const password = document.getElementById('password').value;

    if (!username || !password) {
        alert('Silakan isi semua field');
        return;
    }

    try {
        const response = await fetch('/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        const data = await response.json();

        if (response.ok) {
            // Save token and role to localStorage
            localStorage.setItem('token', data.token);
            localStorage.setItem('role', data.role);
            alert("Login Berhasil!");

            // Redirect based on role
            if (data.role === 'admin') {
                window.location.href = '/admin/dashboard';
            } else {
                window.location.href = '/dashboard';
            }
        } else {
            alert("Gagal: " + data.error);
        }
    } catch (error) {
        alert("Terjadi kesalahan: " + error.message);
    }
}

async function handleRegister(event) {
    event.preventDefault();

    const username = document.getElementById('username').value;
    const password = document.getElementById('password').value;

    if (!username || !password) {
        alert('Silakan isi semua field');
        return;
    }

    if (password.length < 6) {
        alert('Password minimal 6 karakter');
        return;
    }

    try {
        const response = await fetch('/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });

        if (response.ok) {
            alert("Berhasil daftar! Silakan login.");
            window.location.href = '/login';
        } else {
            const data = await response.json();
            alert("Gagal daftar: " + (data.error || "Terjadi kesalahan"));
        }
    } catch (error) {
        alert("Terjadi kesalahan: " + error.message);
    }
}

// Dashboard functions
async function pinjamBarang(button) {
    const token = localStorage.getItem('token');
    if (!token) {
        alert("Silakan Login terlebih dahulu!");
        window.location.href = '/login';
        return;
    }

    const assetId = button.getAttribute('data-asset-id');
    const days = prompt("Mau pinjam berapa hari?", "3");
    if (!days || isNaN(days) || days <= 0) {
        alert("Masukkan jumlah hari yang valid");
        return;
    }

    try {
        const response = await apiRequest('/api/borrow', {
            method: 'POST',
            body: { asset_id: parseInt(assetId), days: parseInt(days) }
        });

        if (response.ok) {
            alert("Berhasil meminjam!");
            location.reload();
        } else {
            const data = await response.json();
            alert("Gagal: " + data.error);
        }
    } catch (error) {
        alert("Terjadi kesalahan: " + error.message);
    }
}

// Initialize when DOM is loaded
document.addEventListener('DOMContentLoaded', function() {
    // Check authentication on protected pages
    if (window.location.pathname !== '/login' && window.location.pathname !== '/register') {
        checkAuth();
    }

    // Update notification count periodically
    if (localStorage.getItem('token')) {
        updateNotificationCount();
        setInterval(updateNotificationCount, 30000); // Update every 30 seconds
    }

    // Add logout functionality to logout buttons
    const logoutButtons = document.querySelectorAll('[onclick="logout()"]');
    logoutButtons.forEach(button => {
        button.addEventListener('click', logout);
    });

    // Add form event listeners for auth pages
    const loginForm = document.querySelector('#username + input[type="password"]');
    if (loginForm && window.location.pathname === '/login') {
        const form = loginForm.closest('form');
        if (form) {
            form.addEventListener('submit', handleLogin);
        }
    }

    const registerForm = document.querySelector('input[placeholder="Username Baru"] + input[type="password"]');
    if (registerForm && window.location.pathname === '/register') {
        const form = registerForm.closest('form');
        if (form) {
            form.addEventListener('submit', handleRegister);
        }
    }

    // History page specific functions
    if (window.location.pathname === '/my-loans') {
        loadLoans();
        loadNotificationCount();
        loadNotifications();
    }

    // Pinjam form specific functions
    if (window.location.pathname === '/user/pinjam') {
        loadAssets();
        const pinjamForm = document.getElementById('pinjamForm');
        if (pinjamForm) {
            pinjamForm.addEventListener('submit', handlePinjamSubmit);
        }
    }
});

// History page functions
async function loadLoans() {
    try {
        const response = await apiRequest('/api/my-loans');
        const result = await response.json();
        const tableBody = document.querySelector('#loanTable tbody');

        if (result.data && result.data.length > 0) {
            tableBody.innerHTML = '';
            result.data.forEach(loan => {
                let statusBadge = '';

                switch(loan.Status) {
                    case 'terlambat':
                        statusBadge = '<span class="badge bg-danger">Terlambat</span>';
                        break;
                    case 'kembali':
                        statusBadge = '<span class="badge bg-success">Dikembalikan</span>';
                        break;
                    case 'dipinjam':
                        statusBadge = '<span class="badge bg-primary">Dipinjam</span>';
                        break;
                }

                let actionBtn = '';
                if (loan.Status === 'dipinjam' || loan.Status === 'terlambat') {
                    actionBtn = `<button class="btn btn-warning btn-sm" onclick="returnItem('${loan.ID}')">
                        <i class="fas fa-undo"></i> Kembalikan
                    </button>`;
                }

                const row = `
                    <tr>
                        <td>${loan.Asset ? loan.Asset.Name : 'N/A'}</td>
                        <td>${new Date(loan.BorrowDate).toLocaleDateString('id-ID')}</td>
                        <td>${new Date(loan.ReturnDate).toLocaleDateString('id-ID')}</td>
                        <td>${statusBadge}</td>
                        <td>${actionBtn}</td>
                    </tr>
                `;
                tableBody.innerHTML += row;
            });
        } else {
            tableBody.innerHTML = '<tr><td colspan="5" class="text-center text-muted">Belum ada riwayat peminjaman</td></tr>';
        }
    } catch (error) {
        console.error('Error loading loans:', error);
    }
}

async function returnItem(loanId) {
    if (confirm('Apakah Anda yakin ingin mengembalikan barang ini?')) {
        try {
            const response = await apiRequest(`/api/return/${loanId}`, { method: 'POST' });

            if (response.ok) {
                alert('Barang berhasil dikembalikan!');
                loadLoans();
            } else {
                const result = await response.json();
                alert('Error: ' + result.error);
            }
        } catch (error) {
            alert('Terjadi kesalahan: ' + error.message);
        }
    }
}

async function loadNotificationCount() {
    try {
        const response = await apiRequest('/api/notifications/unread-count');
        const result = await response.json();
        document.getElementById('notifCount').textContent = result.count;
    } catch (error) {
        console.error('Error loading notification count:', error);
    }
}

async function loadNotifications() {
    try {
        const response = await apiRequest('/api/notifications');
        const result = await response.json();
        const notifList = document.getElementById('notifList');

        if (result.data && result.data.length > 0) {
            notifList.innerHTML = '';
            result.data.forEach(notification => {
                const notifElement = document.createElement('div');
                notifElement.className = `alert alert-${getNotificationClass(notification.Type)} ${notification.IsRead ? '' : 'border-start border-4'}`;
                notifElement.innerHTML = `
                    <div class="d-flex justify-content-between align-items-start">
                        <div class="flex-grow-1">
                            <h6 class="alert-heading mb-2">
                                <i class="${getNotificationIcon(notification.Type)}"></i>
                                ${notification.Title}
                            </h6>
                            <p class="mb-2">${notification.Message}</p>
                            <small class="text-muted">
                                ${new Date(notification.CreatedAt).toLocaleString('id-ID')}
                            </small>
                        </div>
                        ${!notification.IsRead ? `
                            <button class="btn btn-sm btn-outline-primary ms-3" onclick="markAsRead(${notification.ID})">
                                <i class="fas fa-check"></i>
                            </button>
                        ` : ''}
                    </div>
                `;
                notifList.appendChild(notifElement);
            });
        } else {
            notifList.innerHTML = '<p class="text-muted text-center">Tidak ada notifikasi</p>';
        }
    } catch (error) {
        console.error('Error loading notifications:', error);
    }
}

function getNotificationClass(type) {
    switch(type) {
        case 'overdue': return 'danger';
        case 'reminder': return 'warning';
        case 'system': return 'info';
        default: return 'secondary';
    }
}

function getNotificationIcon(type) {
    switch(type) {
        case 'overdue': return 'fas fa-exclamation-triangle';
        case 'reminder': return 'fas fa-clock';
        case 'system': return 'fas fa-info-circle';
        default: return 'fas fa-bell';
    }
}

async function markAsRead(notificationId) {
    try {
        const response = await apiRequest(`/api/notifications/${notificationId}/read`, { method: 'POST' });

        if (response.ok) {
            loadNotifications();
            loadNotificationCount();
        }
    } catch (error) {
        console.error('Error marking notification as read:', error);
    }
}

function showNotifications() {
    loadNotifications();
    const modal = new bootstrap.Modal(document.getElementById('notificationModal'));
    modal.show();
}

// Pinjam form functions
let assets = [];

async function loadAssets() {
    try {
        const response = await fetch('/assets');
        const result = await response.json();
        assets = result.data;

        const select = document.getElementById('assetSelect');
        if (select) {
            assets.forEach(asset => {
                if (asset.available > 0) {
                    const option = document.createElement('option');
                    option.value = asset.ID;
                    option.textContent = `${asset.name} (${asset.available} tersedia)`;
                    select.appendChild(option);
                }
            });

            // Add change event listener
            select.addEventListener('change', function() {
                const assetId = this.value;
                const assetInfo = document.getElementById('selectedAssetInfo');
                const assetInfoContent = document.getElementById('assetInfo');

                if (assetId) {
                    const asset = assets.find(a => a.ID == assetId);
                    if (asset) {
                        assetInfoContent.innerHTML = `
                            <strong>${asset.name}</strong><br>
                            Kategori: ${asset.category}<br>
                            Total Stok: ${asset.total_stock}<br>
                            Tersedia: ${asset.available}
                        `;
                        assetInfo.style.display = 'block';
                    }
                } else {
                    assetInfo.style.display = 'none';
                }
            });
        }
    } catch (error) {
        console.error('Error loading assets:', error);
    }
}

async function handlePinjamSubmit(e) {
    e.preventDefault();

    const data = {
        asset_id: parseInt(document.getElementById('assetSelect').value),
        days: parseInt(document.getElementById('days').value)
    };

    try {
        const response = await apiRequest('/api/borrow', {
            method: 'POST',
            body: data
        });

        const result = await response.json();

        if (response.ok) {
            alert('Peminjaman berhasil diajukan!');
            window.location.href = '/my-loans';
        } else {
            alert('Error: ' + result.error);
        }
    } catch (error) {
        alert('Terjadi kesalahan: ' + error.message);
    }
}

// Admin functions
let currentAssetId = null;

function editStock(assetId) {
    currentAssetId = assetId;

    // Cari data asset di tabel untuk nama
    const rows = document.querySelectorAll('#assetTable tbody tr');
    rows.forEach(row => {
        const cells = row.querySelectorAll('td');
        if (cells[5].querySelector(`[onclick*="editStock(${assetId})"]`)) {
            document.getElementById('editAssetName').value = cells[0].textContent;
            document.getElementById('editNewStock').value = parseInt(cells[2].textContent);
        }
    });

    const modal = new bootstrap.Modal(document.getElementById('editModal'));
    modal.show();
}

async function saveStock() {
    const newStock = parseInt(document.getElementById('editNewStock').value);

    if (newStock < 0) {
        alert('Stok tidak boleh negatif!');
        return;
    }

    try {
        const response = await apiRequest('/admin/stok', {
            method: 'PUT',
            body: {
                asset_id: currentAssetId,
                new_stock: newStock
            }
        });

        const data = await response.json();

        if (response.ok) {
            alert('Stok berhasil diupdate!');
            location.reload();
        } else {
            alert('Gagal: ' + data.error);
        }
    } catch (error) {
        alert('Terjadi kesalahan: ' + error.message);
    }
}

async function viewDetail(assetId) {
    try {
        const response = await apiRequest(`/admin/stok/${assetId}`);
        const data = await response.json();

        if (response.ok) {
            let content = `
                <h4>${data.asset.name}</h4>
                <p><strong>Total Stok:</strong> ${data.asset.total_stock}</p>
                <p><strong>Tersedia:</strong> ${data.asset.available}</p>
                <p><strong>Dipinjam:</strong> ${data.active_loans}</p>

                <h5>Peminjaman Aktif:</h5>
            `;

            if (data.active_loan_details.length === 0) {
                content += '<p>Tidak ada peminjaman aktif.</p>';
            } else {
                content += '<ul class="list-group">';
                data.active_loan_details.forEach(loan => {
                    content += `<li class="list-group-item">
                        <strong>${loan.User.username}</strong> -
                        Pinjam: ${new Date(loan.BorrowDate).toLocaleDateString('id-ID')} -
                        Kembali: ${new Date(loan.ReturnDate).toLocaleDateString('id-ID')}
                    </li>`;
                });
                content += '</ul>';
            }

            document.getElementById('detailContent').innerHTML = content;
            const modal = new bootstrap.Modal(document.getElementById('detailModal'));
            modal.show();
        } else {
            alert('Gagal memuat detail: ' + data.error);
        }
    } catch (error) {
        alert('Terjadi kesalahan: ' + error.message);
    }
}

async function resetStock(assetId) {
    if (!confirm('Yakin ingin reset stok? Stok akan disesuaikan dengan peminjaman aktif.')) {
        return;
    }

    try {
        const response = await apiRequest(`/admin/stok/reset/${assetId}`, {
            method: 'POST'
        });

        const data = await response.json();

        if (response.ok) {
            alert('Stok berhasil direset!');
            location.reload();
        } else {
            alert('Gagal: ' + data.error);
        }
    } catch (error) {
        alert('Terjadi kesalahan: ' + error.message);
    }
}
