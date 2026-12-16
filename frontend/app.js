const isLocalStatic =
  window.location.protocol === 'file:' ||
  ((window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1') &&
    window.location.port !== '8080');
const API_ORIGIN = isLocalStatic ? 'http://localhost:8080' : window.location.origin;
const API_BASE = `${API_ORIGIN}/api/v1`;

const STATUS_LABEL = {
  pending: 'Menunggu',
  verified: 'Terverifikasi',
  in_progress: 'Dikerjakan',
  resolved: 'Selesai',
  rejected: 'Ditolak',
};

const APPEAL_LABEL = {
  pending: 'Menunggu Tinjauan Admin',
  approved: 'Banding Disetujui (Rating Dikecualikan)',
  rejected: 'Banding Ditolak',
};

const MONTH_NAMES = [
  'Semua Bulan', 'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
];

const PAGE_SIZE = 10;

const state = {
  view: 'reports',
  adminTab: 'reports',
  staffTab: 'tasks',
  staffFilter: '',
  reportsPage: 1,
  staffPage: 1,
  adminReportsPage: 1,
  token: localStorage.getItem('maleoreport_token') || '',
  profile: null,
  categories: [],
  regencies: [],
  reports: [],
  mineOnly: false,
  map: null,
  marker: null,
  createPhotoQueue: null,
};

function formatOnlineStatus(lastSeenIso) {
  if (!lastSeenIso) return '<span class="text-slate-400">Belum pernah online</span>';
  const diffMin = (Date.now() - new Date(lastSeenIso).getTime()) / 60000;
  if (diffMin <= 5) {
    return '<span class="inline-flex items-center gap-1 text-emerald-700 font-semibold"><span class="w-2 h-2 rounded-full bg-emerald-500"></span>Online</span>';
  }
  return `<span class="text-slate-500">Terakhir aktif: ${formatDate(lastSeenIso)}</span>`;
}

function renderPagination(container, currentPage, totalItems, onPageChange) {
  if (!container) return;
  const totalPages = Math.max(1, Math.ceil(totalItems / PAGE_SIZE));
  if (totalItems <= PAGE_SIZE) {
    container.innerHTML = '';
    return;
  }
  const start = (currentPage - 1) * PAGE_SIZE + 1;
  const end = Math.min(totalItems, currentPage * PAGE_SIZE);

  container.innerHTML = `
    <span class="text-xs text-slate-500">Menampilkan ${start}–${end} dari ${totalItems} data (Halaman ${currentPage}/${totalPages})</span>
    <div class="flex items-center gap-1.5">
      <button type="button" data-pg-prev ${currentPage <= 1 ? 'disabled' : ''} class="px-3 py-1.5 rounded-lg border border-slate-300 bg-white hover:bg-slate-50 text-xs font-semibold text-slate-700 disabled:opacity-40">&larr; Sebelumnya</button>
      <button type="button" data-pg-next ${currentPage >= totalPages ? 'disabled' : ''} class="px-3 py-1.5 rounded-lg border border-slate-300 bg-white hover:bg-slate-50 text-xs font-semibold text-slate-700 disabled:opacity-40">Berikutnya &rarr;</button>
    </div>
  `;
  const prevBtn = container.querySelector('[data-pg-prev]');
  const nextBtn = container.querySelector('[data-pg-next]');
  if (prevBtn) prevBtn.onclick = () => onPageChange(currentPage - 1);
  if (nextBtn) nextBtn.onclick = () => onPageChange(currentPage + 1);
}

function mountPhotoQueue(container, { max = 3 } = {}) {
  const files = [];
  const uid = `pq-${Math.random().toString(36).slice(2, 8)}`;

  function render() {
    const remaining = max - files.length;
    container.innerHTML = `
      <div class="space-y-2.5">
        <div class="flex flex-wrap items-center gap-2">
          <input id="${uid}" type="file" accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp" class="hidden" />
          <button type="button" data-pq-add class="px-3 py-1.5 rounded-lg border border-brand-600/40 bg-brand-50 hover:bg-brand-100 text-brand-800 text-xs font-semibold transition disabled:opacity-40" ${remaining <= 0 ? 'disabled' : ''}>
            + Tambah Foto (${files.length}/${max})
          </button>
          <span class="text-[11px] text-slate-500">${files.length === 0 ? 'Belum ada foto dipilih' : `${files.length} foto siap diunggah`}</span>
        </div>
        ${files.length > 0 ? `
          <div class="grid grid-cols-3 gap-2">
            ${files.map((item, idx) => `
              <div class="relative group rounded-lg overflow-hidden border border-slate-200 bg-slate-100">
                <a href="${item.url}" target="_blank" rel="noopener" title="Klik untuk pratinjau penuh">
                  <img src="${item.url}" alt="Pratinjau ${idx + 1}" class="w-full h-24 object-cover" />
                </a>
                <button type="button" data-pq-del="${idx}" title="Hapus foto" class="absolute top-1 right-1 w-6 h-6 rounded-full bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold flex items-center justify-center shadow">&times;</button>
                <span class="block text-[10px] text-slate-600 bg-white/95 px-1.5 py-0.5 truncate">${esc(item.file.name)}</span>
              </div>
            `).join('')}
          </div>
        ` : ''}
      </div>
    `;

    const input = container.querySelector(`#${uid}`);
    const addBtn = container.querySelector('[data-pq-add]');
    if (addBtn && input) {
      addBtn.onclick = () => input.click();
      input.onchange = () => {
        const f = input.files?.[0];
        if (!f) return;
        if (files.length >= max) {
          toast(`Maksimal ${max} foto`, 'error');
          return;
        }
        if (f.size > 5 * 1024 * 1024) {
          toast('Ukuran foto maksimal 5MB', 'error');
          input.value = '';
          return;
        }
        files.push({ file: f, url: URL.createObjectURL(f) });
        render();
      };
    }

    container.querySelectorAll('[data-pq-del]').forEach((btn) => {
      btn.onclick = () => {
        const idx = Number(btn.dataset.pqDel);
        const removed = files.splice(idx, 1)[0];
        if (removed) URL.revokeObjectURL(removed.url);
        render();
      };
    });
  }

  render();

  return {
    getFiles: () => files.map((x) => x.file),
    clear: () => {
      while (files.length) {
        const removed = files.pop();
        if (removed) URL.revokeObjectURL(removed.url);
      }
      render();
    },
  };
}

function esc(str) {
  return String(str ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

function formatDate(iso) {
  if (!iso) return '-';
  return new Date(iso).toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

function statusBadge(status) {
  const label = STATUS_LABEL[status] || status;
  return `<span class="status-badge status-${esc(status)}">${esc(label)}</span>`;
}

function renderStars(rating) {
  if (!rating) return '';
  return `<span class="text-amber-500 font-bold tracking-tight">${'★'.repeat(rating)}${'☆'.repeat(5 - rating)}</span>`;
}

function renderPhotoGrid(photos, label = '') {
  if (!photos || photos.length === 0) return '';
  return `
    <div>
      ${label ? `<p class="text-xs font-semibold text-slate-600 mb-1.5">${esc(label)}</p>` : ''}
      <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
        ${photos.map((p) => `
          <a href="${API_ORIGIN}${esc(p)}" target="_blank" rel="noopener" class="block overflow-hidden rounded-lg border border-slate-200 bg-slate-100 hover:opacity-90 transition">
            <img src="${API_ORIGIN}${esc(p)}" alt="Foto bukti" class="w-full h-28 object-cover" />
          </a>
        `).join('')}
      </div>
    </div>
  `;
}

function mapsLink(lat, lng) {
  return `https://www.google.com/maps?q=${encodeURIComponent(lat)},${encodeURIComponent(lng)}`;
}

function toast(message, type = 'success') {
  const wrap = document.getElementById('toast-container');
  const el = document.createElement('div');
  const styles = type === 'error' ? 'bg-rose-700 text-white' : 'bg-slate-900 text-white';
  el.className = `${styles} text-xs sm:text-sm font-medium px-4 py-2.5 rounded-xl shadow-lg transition`;
  el.textContent = message;
  wrap.appendChild(el);
  setTimeout(() => el.remove(), 3500);
}

async function api(path, options = {}) {
  const headers = { ...(options.headers || {}) };
  if (state.token) {
    headers.Authorization = `Bearer ${state.token}`;
  }
  if (options.body && !(options.body instanceof FormData) && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const text = await res.text();
  let json = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = null;
  }

  if (!res.ok) {
    throw new Error(json?.message || `Permintaan gagal (${res.status})`);
  }
  return json;
}

async function checkHealth() {
  const alertBox = document.getElementById('api-offline-alert');
  try {
    const res = await fetch(`${API_ORIGIN}/health`);
    if (!res.ok) throw new Error();
    alertBox.classList.add('hidden');
    return true;
  } catch {
    alertBox.classList.remove('hidden');
    return false;
  }
}

async function loadCurrentProfile() {
  if (!state.token) {
    state.profile = null;
    renderAuthUI();
    return;
  }
  try {
    const res = await api('/auth/me');
    state.profile = res.data;
  } catch {
    state.token = '';
    state.profile = null;
    localStorage.removeItem('maleoreport_token');
  }
  renderAuthUI();
}

function renderAuthUI() {
  const box = document.getElementById('auth-controls');
  const role = state.profile?.role || '';
  const isAdmin = role === 'admin';
  const isStaff = role === 'petugas';
  const showCreate = !state.profile || role === 'warga';

  document.getElementById('nav-admin-desktop').classList.toggle('hidden', !isAdmin);
  document.getElementById('nav-admin-mobile').classList.toggle('hidden', !isAdmin);
  document.getElementById('nav-staff-desktop').classList.toggle('hidden', !isStaff);
  document.getElementById('nav-staff-mobile').classList.toggle('hidden', !isStaff);
  document.getElementById('nav-create-desktop').classList.toggle('hidden', !showCreate);
  document.getElementById('nav-create-mobile').classList.toggle('hidden', !showCreate);
  document.getElementById('toggle-mine-btn').classList.toggle('hidden', role !== 'warga');

  const gate = document.getElementById('create-auth-gate');
  const card = document.getElementById('create-form-card');
  gate.classList.toggle('hidden', Boolean(state.profile));
  card.classList.toggle('hidden', !state.profile);

  if (!state.profile) {
    box.innerHTML = `
      <button type="button" id="open-login-btn" class="px-3.5 py-2 rounded-lg text-xs sm:text-sm font-semibold text-slate-700 hover:bg-slate-100 transition">Masuk</button>
      <button type="button" id="open-register-btn" class="px-3.5 py-2 rounded-lg text-xs sm:text-sm font-semibold bg-brand-700 hover:bg-brand-800 text-white transition">Daftar</button>
    `;
    document.getElementById('open-login-btn').onclick = () => openAuthModal('login');
    document.getElementById('open-register-btn').onclick = () => openAuthModal('register');
    return;
  }

  const tag = state.profile.staff_code
    ? `<span class="px-2 py-0.5 rounded bg-brand-100 text-brand-900 font-mono text-[10px] font-bold">${esc(state.profile.staff_code)}</span>`
    : `<span class="px-2 py-0.5 rounded bg-slate-100 text-slate-700 text-[10px] font-bold uppercase">${esc(role)}</span>`;

  box.innerHTML = `
    <button type="button" id="open-profile-btn" class="flex items-center gap-2 px-2.5 py-1.5 rounded-lg hover:bg-slate-100 transition" title="Lihat profil akun">
      <span class="hidden sm:inline text-xs font-semibold text-slate-800 max-w-[130px] truncate">${esc(state.profile.name)}</span>
      ${tag}
    </button>
    <button type="button" id="logout-btn" class="px-3 py-1.5 rounded-lg border border-slate-300 text-xs font-semibold text-slate-700 hover:bg-slate-100 transition">Keluar</button>
  `;
  document.getElementById('open-profile-btn').onclick = openProfileModal;
  document.getElementById('logout-btn').onclick = logout;
}

function logout() {
  state.token = '';
  state.profile = null;
  state.mineOnly = false;
  localStorage.removeItem('maleoreport_token');
  renderAuthUI();
  if (state.view === 'admin' || state.view === 'staff') switchView('reports');
  loadReports();
  toast('Berhasil keluar dari akun');
}

function switchView(view) {
  if (view === 'admin' && state.profile?.role !== 'admin') {
    toast('Akses khusus admin', 'error');
    return;
  }
  if (view === 'staff' && state.profile?.role !== 'petugas') {
    toast('Akses khusus petugas', 'error');
    return;
  }
  state.view = view;
  document.querySelectorAll('.view-section').forEach((sec) => {
    sec.classList.toggle('hidden', sec.id !== `view-${view}`);
  });
  document.querySelectorAll('[data-nav]').forEach((btn) => {
    btn.classList.toggle('active', btn.dataset.nav === view);
  });

  if (view === 'create') {
    setTimeout(initCreateMap, 50);
  } else if (view === 'staff') {
    renderStaffView();
  } else if (view === 'admin') {
    switchAdminTab(state.adminTab);
  }
}

function switchAdminTab(tab) {
  state.adminTab = tab;
  document.querySelectorAll('.admin-subpanel').forEach((p) => {
    p.classList.toggle('hidden', p.id !== `admin-panel-${tab}`);
  });
  document.querySelectorAll('[data-admin-tab]').forEach((b) => {
    b.classList.toggle('active', b.dataset.adminTab === tab);
  });
  renderAdminView();
}

function initCreateMap() {
  const el = document.getElementById('create-map');
  if (!el || typeof L === 'undefined') return;

  const defaultLat = -0.8917;
  const defaultLng = 119.8707;

  if (!state.map) {
    state.map = L.map(el).setView([defaultLat, defaultLng], 12);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      attribution: '&copy; OpenStreetMap',
    }).addTo(state.map);

    state.marker = L.marker([defaultLat, defaultLng], { draggable: true }).addTo(state.map);
    setCreateCoords(defaultLat, defaultLng, false);

    state.map.on('click', (e) => {
      setCreateCoords(e.latlng.lat, e.latlng.lng, false);
    });
    state.marker.on('dragend', () => {
      const pos = state.marker.getLatLng();
      setCreateCoords(pos.lat, pos.lng, false);
    });
  } else {
    state.map.invalidateSize();
  }
}

function setCreateCoords(lat, lng, recenter = true) {
  const fLat = Number(lat).toFixed(6);
  const fLng = Number(lng).toFixed(6);
  document.getElementById('create-lat').value = fLat;
  document.getElementById('create-lng').value = fLng;
  if (state.marker) state.marker.setLatLng([lat, lng]);
  if (recenter && state.map) state.map.setView([lat, lng], 14);
}

async function loadMasterData() {
  const [catRes, regRes] = await Promise.all([api('/categories'), api('/regencies')]);
  state.categories = catRes.data || [];
  state.regencies = regRes.data || [];

  const catOptions = state.categories.map((c) => `<option value="${c.id}">${esc(c.name)}</option>`).join('');
  document.getElementById('filter-category').innerHTML = '<option value="">Semua Kategori</option>' + catOptions;
  document.getElementById('create-category').innerHTML = '<option value="">Pilih kategori...</option>' + catOptions;
  document.getElementById('admin-filter-category').innerHTML = '<option value="">Semua Kategori</option>' + catOptions;

  const regOptions = state.regencies.map((r) => `<option value="${r.id}">${esc(r.name)}</option>`).join('');
  document.getElementById('filter-regency').innerHTML = '<option value="">Semua Wilayah Sulteng</option>' + regOptions;
  document.getElementById('create-regency').innerHTML = '<option value="">Pilih kabupaten/kota...</option>' + regOptions;
  document.getElementById('staff-regency-input').innerHTML = '<option value="">Pilih wilayah tugas...</option>' + regOptions;
  document.getElementById('admin-filter-regency').innerHTML = '<option value="">Semua Wilayah</option>' + regOptions;

  const staffCatBox = document.getElementById('staff-categories-box');
  if (staffCatBox) {
    staffCatBox.innerHTML = state.categories.map((c) => `
      <label class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border border-slate-200 bg-slate-50 hover:bg-slate-100 text-xs font-medium text-slate-700 cursor-pointer">
        <input type="checkbox" name="staff-category-id" value="${c.id}" class="rounded border-slate-300 text-brand-700" />
        <span>${esc(c.name)}</span>
      </label>
    `).join('');
  }
}

async function loadStats() {
  try {
    const res = await api('/stats');
    const s = res.data;
    document.getElementById('stat-total').textContent = s.total ?? 0;
    document.getElementById('stat-pending').textContent = s.by_status?.pending ?? 0;
    document.getElementById('stat-active').textContent = (s.by_status?.verified ?? 0) + (s.by_status?.in_progress ?? 0);
    document.getElementById('stat-resolved').textContent = s.by_status?.resolved ?? 0;
  } catch {
  }
}

function renderReportCard(rep) {
  const photoCount = (rep.photos || []).length;
  return `
    <article class="bg-white border border-slate-200 rounded-2xl p-5 shadow-xs hover:border-brand-600/50 transition flex flex-col justify-between gap-4">
      <div class="space-y-2.5">
        <div class="flex items-center justify-between gap-2">
          <span class="font-mono text-xs font-bold text-brand-700">${esc(rep.ticket_code)}</span>
          <div class="flex items-center gap-2">
            ${rep.rating ? `<span class="text-xs font-bold text-amber-600">★ ${rep.rating}</span>` : ''}
            ${statusBadge(rep.status)}
          </div>
        </div>
        <h3 class="font-bold text-slate-900 text-base leading-snug">${esc(rep.title)}</h3>
        <p class="text-sm text-slate-600 line-clamp-2">${esc(rep.description)}</p>
        <div class="flex flex-wrap gap-1.5 pt-1 text-[11px] font-medium">
          <span class="px-2 py-0.5 rounded-md bg-slate-100 text-slate-700">${esc(rep.regency_name)}</span>
          <span class="px-2 py-0.5 rounded-md bg-slate-100 text-slate-700">${esc(rep.category_name)}</span>
          ${photoCount > 0 ? `<span class="px-2 py-0.5 rounded-md bg-brand-50 text-brand-800">${photoCount} Foto</span>` : ''}
          ${rep.assigned_staff_code ? `<span class="px-2 py-0.5 rounded-md bg-indigo-50 text-indigo-800 font-mono">${esc(rep.assigned_staff_code)}</span>` : ''}
        </div>
      </div>
      <div class="pt-3 border-t border-slate-100 flex items-center justify-between gap-2 text-xs text-slate-500">
        <span class="truncate">${esc(rep.reporter_name)} &middot; ${formatDate(rep.created_at)}</span>
        <button type="button" data-open-report="${rep.id}" class="font-semibold text-brand-700 hover:text-brand-900 shrink-0">Detail &rarr;</button>
      </div>
    </article>
  `;
}

async function loadReports() {
  const listEl = document.getElementById('reports-list');
  const countEl = document.getElementById('report-count-label');

  try {
    const params = new URLSearchParams();
    const search = document.getElementById('filter-search').value.trim();
    const reg = document.getElementById('filter-regency').value;
    const cat = document.getElementById('filter-category').value;
    const status = document.getElementById('filter-status').value;
    const month = document.getElementById('filter-month').value;
    const year = document.getElementById('filter-year').value;
    if (search) params.set('search', search);
    if (reg) params.set('regency_id', reg);
    if (cat) params.set('category_id', cat);
    if (status) params.set('status', status);
    if (month) params.set('month', month);
    if (year) params.set('year', year);
    const q = params.toString() ? `?${params.toString()}` : '';

    const endpoint = state.mineOnly && state.profile ? `/reports/mine${q}` : `/reports${q}`;
    const res = await api(endpoint);
    const data = res.data || [];

    state.reports = data;
    const totalPages = Math.max(1, Math.ceil(data.length / PAGE_SIZE));
    if (state.reportsPage > totalPages) state.reportsPage = 1;
    countEl.textContent = `Menampilkan ${data.length} laporan`;

    const pgEl = document.getElementById('reports-pagination');
    if (data.length === 0) {
      listEl.innerHTML = `
        <div class="md:col-span-2 bg-white border border-slate-200 rounded-2xl p-10 text-center">
          <p class="text-sm font-semibold text-slate-700">Belum ada laporan yang cocok dengan filter.</p>
          <p class="text-xs text-slate-500 mt-1">Coba ubah filter atau kirim aduan baru.</p>
        </div>
      `;
      renderPagination(pgEl, 1, 0, () => {});
      return;
    }

    const start = (state.reportsPage - 1) * PAGE_SIZE;
    const slice = data.slice(start, start + PAGE_SIZE);
    listEl.innerHTML = slice.map(renderReportCard).join('');
    listEl.querySelectorAll('[data-open-report]').forEach((btn) => {
      btn.onclick = () => openReportDetail(Number(btn.dataset.openReport));
    });
    renderPagination(pgEl, state.reportsPage, data.length, (nextPage) => {
      state.reportsPage = nextPage;
      loadReports();
      window.scrollTo({ top: 0, behavior: 'smooth' });
    });
  } catch (err) {
    countEl.textContent = 'Gagal memuat laporan';
    listEl.innerHTML = `<div class="md:col-span-2 bg-white border border-rose-200 rounded-xl p-5 text-sm text-rose-700">${esc(err.message)}</div>`;
  }
}

function renderTimeline(logs) {
  if (!logs || logs.length === 0) {
    return '<p class="text-xs text-slate-500">Belum ada riwayat perubahan status.</p>';
  }
  return `
    <div class="mt-2">
      ${logs.map((l) => `
        <div class="timeline-item">
          <span class="timeline-dot"></span>
          <div class="flex flex-wrap items-center gap-2">
            ${l.old_status ? `<span class="text-xs text-slate-400">${esc(STATUS_LABEL[l.old_status] || l.old_status)} &rarr;</span>` : ''}
            ${statusBadge(l.new_status)}
            <span class="text-[11px] text-slate-400">${formatDate(l.created_at)}</span>
          </div>
          <p class="text-sm text-slate-700 mt-1">${esc(l.note)}</p>
          <p class="text-[11px] text-slate-500 mt-0.5">Oleh: ${esc(l.changed_by_name)} (${esc(l.changed_by_role || '')})</p>
          ${l.photos && l.photos.length > 0 && !(l.new_status === 'pending' && !l.old_status) ? `<div class="mt-2">${renderPhotoGrid(l.photos)}</div>` : ''}
        </div>
      `).join('')}
    </div>
  `;
}

function renderRatingAndAppealSummary(rep) {
  let html = '';
  if (rep.rating) {
    html += `
      <div class="rounded-xl bg-amber-50/70 border border-amber-200/80 p-4 space-y-1.5">
        <div class="flex items-center justify-between gap-2">
          <p class="text-xs font-bold uppercase text-amber-900">Penilaian Pelapor</p>
          <span class="text-sm">${renderStars(rep.rating)} <strong class="text-amber-900">${rep.rating}/5</strong></span>
        </div>
        ${rep.feedback ? `<p class="text-sm text-slate-700">"${esc(rep.feedback)}"</p>` : '<p class="text-xs text-slate-500">Tanpa catatan tambahan.</p>'}
      </div>
    `;
  }
  if (rep.appeal) {
    const ap = rep.appeal;
    html += `
      <div class="rounded-xl bg-slate-50 border border-slate-200 p-4 space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <p class="text-xs font-bold uppercase text-slate-800">Banding Petugas (${esc(ap.staff_code)})</p>
          <span class="text-xs font-bold px-2.5 py-0.5 rounded-full bg-slate-200 text-slate-800">${esc(APPEAL_LABEL[ap.status] || ap.status)}</span>
        </div>
        <p class="text-sm text-slate-700">${esc(ap.reason)}</p>
        ${renderPhotoGrid(ap.photos, 'Bukti Foto Banding')}
        ${ap.admin_note ? `<p class="text-xs text-slate-600 pt-1 border-t border-slate-200"><strong>Catatan Admin:</strong> ${esc(ap.admin_note)}</p>` : ''}
      </div>
    `;
  }
  return html;
}

async function trackTicket(code) {
  const resultEl = document.getElementById('track-result');
  const trimmed = code.trim().toUpperCase();
  if (!trimmed) return;

  resultEl.innerHTML = '<div class="bg-white border border-slate-200 rounded-2xl p-6 text-sm text-slate-500">Mencari tiket...</div>';
  try {
    const res = await api(`/reports/track/${encodeURIComponent(trimmed)}`);
    const rep = res.data;
    resultEl.innerHTML = `
      <div class="bg-white border border-slate-200 rounded-2xl p-6 shadow-xs space-y-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <span class="font-mono text-xs font-bold text-brand-700">${esc(rep.ticket_code)}</span>
            <h3 class="text-lg font-bold text-slate-900 mt-0.5">${esc(rep.title)}</h3>
            <p class="text-xs text-slate-500 mt-1">
              ${esc(rep.regency_name)} &middot; ${esc(rep.category_name)} &middot; Pelapor: ${esc(rep.reporter_name)}
              ${rep.assigned_name ? ` &middot; Petugas: <strong class="text-slate-700">${esc(rep.assigned_staff_code)} (${esc(rep.assigned_name)})</strong>` : ''}
            </p>
          </div>
          ${statusBadge(rep.status)}
        </div>

        <p class="text-sm text-slate-700 leading-relaxed">${esc(rep.description)}</p>
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-600 bg-slate-50 border border-slate-200/80 rounded-xl px-3.5 py-2.5">
          <span><strong class="text-slate-800">Lokasi:</strong> ${esc(rep.address)} (${rep.latitude.toFixed(5)}, ${rep.longitude.toFixed(5)})</span>
          <a href="${mapsLink(rep.latitude, rep.longitude)}" target="_blank" rel="noopener" class="font-semibold text-brand-700 hover:underline shrink-0">Buka di Google Maps &rarr;</a>
        </div>

        ${renderPhotoGrid(rep.photos, 'Foto Bukti Pelapor')}
        ${renderRatingAndAppealSummary(rep)}

        <div class="pt-4 border-t border-slate-100">
          <h4 class="text-sm font-bold text-slate-900 mb-2">Riwayat Penanganan</h4>
          ${renderTimeline(rep.logs)}
        </div>
      </div>
    `;
  } catch (err) {
    resultEl.innerHTML = `
      <div class="bg-white border border-rose-200 rounded-2xl p-6 text-sm text-rose-700">
        Tiket <strong class="font-mono">${esc(trimmed)}</strong> tidak ditemukan (${esc(err.message)}).
      </div>
    `;
  }
}

async function openReportDetail(id) {
  const modal = document.getElementById('detail-modal');
  const body = document.getElementById('detail-body');
  document.getElementById('detail-ticket').textContent = 'Memuat...';
  document.getElementById('detail-title').textContent = '';
  body.innerHTML = '<p class="text-sm text-slate-500">Memuat detail laporan...</p>';
  modal.classList.remove('hidden');

  try {
    const res = await api(`/reports/${id}`);
    const rep = res.data;
    document.getElementById('detail-ticket').textContent = rep.ticket_code;
    document.getElementById('detail-title').textContent = rep.title;

    const user = state.profile;
    const role = user?.role || '';
    const isAdmin = role === 'admin';
    const isStaff = role === 'petugas';
    const isOwner = user && user.id === rep.user_id;
    const isAssignedStaff = isStaff && rep.assigned_to === user.id;

    const canModify = isAdmin || (isOwner && rep.status === 'pending');
    const canAddPhoto = isOwner && rep.status === 'pending' && (rep.photos || []).length < 3;
    const canRate = isOwner && (rep.status === 'resolved' || rep.status === 'rejected') && !rep.rating;
    const canAppeal = isAssignedStaff && Boolean(rep.rating) && !rep.appeal;

    let nearestStaff = [];
    if (isAdmin && rep.status === 'pending') {
      try {
        const ns = await api(`/admin/staff/nearest?report_id=${rep.id}`);
        nearestStaff = ns.data || [];
      } catch {
        nearestStaff = [];
      }
    }

    let statusPanelHTML = '';
    if (isAdmin && rep.status === 'pending') {
      const activeMatched = nearestStaff.filter((s) => s.is_active && s.matched_category);
      let assignBodyHTML = '';

      if (activeMatched.length === 1) {
        const auto = activeMatched[0];
        const dist = auto.distance_km != null ? `${auto.distance_km} km` : '-';
        assignBodyHTML = `
          <div class="rounded-lg bg-emerald-50 border border-emerald-200 px-3.5 py-2.5 text-xs text-emerald-950">
            <p class="font-bold text-emerald-800">Tim Tujuan Otomatis (Sesuai Wilayah &amp; Kategori)</p>
            <p class="mt-0.5"><span class="font-mono font-bold">${esc(auto.staff_code)}</span> &middot; ${esc(auto.name)} &middot; ${dist} &middot; ${auto.active_tasks} tugas aktif</p>
            <input type="hidden" id="detail-assign-staff" value="${auto.id}" />
          </div>
        `;
      } else if (nearestStaff.length > 0) {
        const isMultiMatched = activeMatched.length > 1;
        const firstActiveId = nearestStaff.find((s) => s.is_active)?.id;
        const staffOpts = nearestStaff.map((s) => {
          const dist = s.distance_km != null ? `${s.distance_km} km` : '-';
          const statusTxt = s.is_active ? 'Aktif' : 'Nonaktif';
          const disabled = !s.is_active ? 'disabled' : '';
          const selected = isMultiMatched && s.id === firstActiveId ? 'selected' : '';
          return `<option value="${s.id}" ${disabled} ${selected}>${esc(s.staff_code)} · ${esc(s.name)} · ${dist} · ${s.active_tasks} tugas aktif · ${statusTxt}</option>`;
        }).join('');
        const labelTxt = isMultiMatched
          ? `Pilih Tim Bidang ${esc(rep.category_name)} di ${esc(rep.regency_name)} (urut jarak terdekat)`
          : `Belum ada tim khusus kategori ini di ${esc(rep.regency_name)} — pilih tim wilayah tersedia`;
        assignBodyHTML = `
          <label for="detail-assign-staff" class="block text-xs font-semibold text-slate-700 mb-1">${labelTxt}</label>
          <select id="detail-assign-staff" class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-xs sm:text-sm">
            ${isMultiMatched ? '' : '<option value="">-- Pilih tim teknis --</option>'}
            ${staffOpts}
          </select>
        `;
      } else {
        assignBodyHTML = `<p class="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-lg px-3 py-2">Belum ada tim petugas terdaftar di ${esc(rep.regency_name)}. Tambah tim terlebih dahulu di tab Kinerja &amp; Tim.</p>`;
      }

      statusPanelHTML = `
        <form id="detail-status-form" class="rounded-xl bg-brand-50/70 border border-brand-100 p-4 space-y-3">
          <h4 class="text-xs font-bold uppercase tracking-wide text-brand-900">Verifikasi &amp; Penyaluran ke Tim Wilayah</h4>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <select id="detail-next-status" class="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm">
              <option value="verified">Terverifikasi &amp; Tugaskan Tim</option>
              <option value="rejected">Tolak Laporan</option>
            </select>
            <input id="detail-status-note" type="text" required placeholder="Catatan verifikasi / alasan penolakan..." class="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
          </div>
          <div id="assign-staff-wrap">${assignBodyHTML}</div>
          <button type="submit" class="px-4 py-2 rounded-lg bg-brand-700 hover:bg-brand-800 text-white text-xs font-semibold">Simpan Keputusan</button>
        </form>
      `;
    } else if (isAssignedStaff && (rep.status === 'verified' || rep.status === 'in_progress')) {
      const nextStatus = rep.status === 'verified' ? 'in_progress' : 'resolved';
      const photoRequired = nextStatus === 'resolved';
      statusPanelHTML = `
        <form id="detail-status-form" class="rounded-xl bg-indigo-50/70 border border-indigo-200/80 p-4 space-y-3">
          <h4 class="text-xs font-bold uppercase tracking-wide text-indigo-900">
            ${nextStatus === 'in_progress' ? 'Mulai Pengerjaan Lapangan' : 'Selesaikan Pekerjaan (Wajib Foto Bukti)'}
          </h4>
          <input type="hidden" id="detail-next-status" value="${nextStatus}" />
          <input id="detail-status-note" type="text" required placeholder="${nextStatus === 'in_progress' ? 'Catatan progres di lokasi...' : 'Ringkasan hasil perbaikan...'}" class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm" />
          <div>
            <p class="block text-xs font-semibold text-slate-700 mb-1">
              Foto Dokumentasi Tim ${photoRequired ? '<span class="text-rose-600">* (wajib 1–3 foto)</span>' : '<span class="font-normal text-slate-500">(opsional, 0–3 foto)</span>'}
            </p>
            <div id="detail-status-photo-queue"></div>
          </div>
          <button type="submit" class="px-4 py-2 rounded-lg bg-indigo-700 hover:bg-indigo-800 text-white text-xs font-semibold">
            ${nextStatus === 'in_progress' ? 'Tandai Sedang Dikerjakan' : 'Tandai Selesai'}
          </button>
        </form>
      `;
    }

    body.innerHTML = `
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap gap-1.5 text-xs font-medium">
          <span class="px-2.5 py-1 rounded-md bg-slate-100 text-slate-700">${esc(rep.regency_name)}</span>
          <span class="px-2.5 py-1 rounded-md bg-slate-100 text-slate-700">${esc(rep.category_name)}</span>
          ${rep.assigned_staff_code ? `<span class="px-2.5 py-1 rounded-md bg-indigo-50 text-indigo-800 font-mono">${esc(rep.assigned_staff_code)} · ${esc(rep.assigned_name)}</span>` : ''}
        </div>
        ${statusBadge(rep.status)}
      </div>

      <div class="space-y-2 text-sm text-slate-700">
        <p class="leading-relaxed">${esc(rep.description)}</p>
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-600 bg-slate-50 border border-slate-200/80 rounded-lg px-3 py-2">
          <span><strong class="text-slate-700">Alamat:</strong> ${esc(rep.address)}</span>
          <a href="${mapsLink(rep.latitude, rep.longitude)}" target="_blank" rel="noopener" class="font-semibold text-brand-700 hover:underline">Lihat di Google Maps &rarr;</a>
        </div>
        <p class="text-xs text-slate-500"><strong class="text-slate-700">Pelapor:</strong> ${esc(rep.reporter_name)} &middot; ${formatDate(rep.created_at)}</p>
      </div>

      ${renderPhotoGrid(rep.photos, 'Foto Bukti Pelapor')}
      ${renderRatingAndAppealSummary(rep)}
      ${statusPanelHTML}

      ${canRate ? `
        <form id="detail-rating-form" class="rounded-xl bg-amber-50/80 border border-amber-200 p-4 space-y-3">
          <h4 class="text-xs font-bold uppercase text-amber-900">Beri Rating &amp; Ulasan Penanganan</h4>
          <div id="star-picker" class="flex items-center gap-1.5">
            ${[1, 2, 3, 4, 5].map((n) => `<button type="button" data-star="${n}" class="star-btn active" aria-label="${n} bintang">★</button>`).join('')}
            <span id="star-label" class="ml-2 text-xs font-bold text-amber-900">5 / 5</span>
          </div>
          <input type="hidden" id="rating-value" value="5" />
          <div>
            <textarea id="rating-feedback" rows="2" placeholder="Tulis ulasan penanganan (wajib min. 15 karakter untuk rating 1–3 bintang)..." class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"></textarea>
            <p id="rating-hint" class="text-[11px] text-amber-800 mt-1 hidden">Untuk rating 1–3 bintang, alasan wajib diisi minimal 15 karakter.</p>
          </div>
          <button type="submit" class="px-4 py-2 rounded-lg bg-amber-600 hover:bg-amber-700 text-white text-xs font-semibold">Kirim Penilaian</button>
        </form>
      ` : ''}

      ${canAppeal ? `
        <form id="detail-appeal-form" class="rounded-xl bg-rose-50/70 border border-rose-200 p-4 space-y-3">
          <h4 class="text-xs font-bold uppercase text-rose-900">Ajukan Banding Rating (Khusus Tim)</h4>
          <p class="text-xs text-rose-800">Jika rating warga dirasa tidak sesuai kondisi lapangan, ajukan banding dengan alasan jelas dan wajib 1–3 foto bukti.</p>
          <textarea id="appeal-reason" rows="2" required minlength="15" placeholder="Jelaskan alasan banding minimal 15 karakter..." class="w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"></textarea>
          <div id="detail-appeal-photo-queue"></div>
          <button type="submit" class="px-4 py-2 rounded-lg bg-rose-700 hover:bg-rose-800 text-white text-xs font-semibold">Kirim Banding ke Admin</button>
        </form>
      ` : ''}

      ${canAddPhoto ? `
        <form id="detail-photo-form" class="rounded-xl bg-slate-50 border border-slate-200 p-3.5 space-y-2.5">
          <p class="text-xs font-semibold text-slate-700">Tambah Foto Bukti Pelapor (${(rep.photos || []).length}/3)</p>
          <div id="detail-add-photo-queue"></div>
          <button type="submit" class="px-3.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-900 text-white text-xs font-semibold">Simpan Foto Tambahan</button>
        </form>
      ` : ''}

      ${canModify ? `
        <details class="rounded-xl border border-slate-200 p-3.5">
          <summary class="text-xs font-bold text-slate-700 cursor-pointer">Edit atau Hapus Laporan</summary>
          <form id="detail-edit-form" class="mt-3 space-y-3">
            <input id="edit-title" type="text" required value="${esc(rep.title)}" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            <input id="edit-address" type="text" required value="${esc(rep.address)}" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
            <textarea id="edit-description" rows="3" required class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm">${esc(rep.description)}</textarea>
            <div class="flex items-center justify-between gap-2">
              <button type="button" id="detail-delete-btn" class="px-3.5 py-2 rounded-lg bg-rose-50 hover:bg-rose-100 text-rose-700 text-xs font-semibold">Hapus Laporan</button>
              <button type="submit" class="px-4 py-2 rounded-lg bg-brand-700 hover:bg-brand-800 text-white text-xs font-semibold">Simpan Perubahan</button>
            </div>
          </form>
        </details>
      ` : ''}

      <div class="pt-3 border-t border-slate-100">
        <h4 class="text-sm font-bold text-slate-900 mb-2">Riwayat Status</h4>
        ${renderTimeline(rep.logs)}
      </div>
    `;

    const nextSel = document.getElementById('detail-next-status');
    const assignWrap = document.getElementById('assign-staff-wrap');
    if (nextSel && assignWrap) {
      nextSel.onchange = () => {
        assignWrap.classList.toggle('hidden', nextSel.value !== 'verified');
      };
    }

    const statusForm = document.getElementById('detail-status-form');
    if (statusForm) {
      const statusQueueEl = document.getElementById('detail-status-photo-queue');
      const statusQueue = statusQueueEl ? mountPhotoQueue(statusQueueEl, { max: 3 }) : null;
      statusForm.onsubmit = async (e) => {
        e.preventDefault();
        const statusVal = document.getElementById('detail-next-status').value;
        const noteVal = document.getElementById('detail-status-note').value;
        const files = statusQueue ? statusQueue.getFiles() : [];

        if (statusVal === 'resolved' && files.length < 1) {
          toast('Wajib mengunggah minimal 1 foto bukti penyelesaian', 'error');
          return;
        }

        const fd = new FormData();
        fd.append('status', statusVal);
        fd.append('note', noteVal);
        const assignSel = document.getElementById('detail-assign-staff');
        if (statusVal === 'verified') {
          if (!assignSel || !assignSel.value) {
            toast('Pilih tim teknis wilayah terlebih dahulu', 'error');
            return;
          }
          fd.append('assigned_to', assignSel.value);
        }
        for (const f of files) fd.append('photos', f);

        try {
          await api(`/reports/${rep.id}/status`, { method: 'PATCH', body: fd });
          toast('Status laporan berhasil diperbarui');
          await refreshAll();
          await openReportDetail(rep.id);
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    }

    const starPicker = document.getElementById('star-picker');
    if (starPicker) {
      const ratingInput = document.getElementById('rating-value');
      const ratingLabel = document.getElementById('star-label');
      const ratingHint = document.getElementById('rating-hint');
      starPicker.querySelectorAll('[data-star]').forEach((btn) => {
        btn.onclick = () => {
          const val = Number(btn.dataset.star);
          ratingInput.value = val;
          ratingLabel.textContent = `${val} / 5`;
          ratingHint.classList.toggle('hidden', val > 3);
          starPicker.querySelectorAll('[data-star]').forEach((b) => {
            b.classList.toggle('active', Number(b.dataset.star) <= val);
          });
        };
      });
    }

    const ratingForm = document.getElementById('detail-rating-form');
    if (ratingForm) {
      ratingForm.onsubmit = async (e) => {
        e.preventDefault();
        const rating = Number(document.getElementById('rating-value').value);
        const feedback = document.getElementById('rating-feedback').value.trim();
        if (rating <= 3 && feedback.length < 15) {
          toast('Alasan wajib diisi minimal 15 karakter untuk rating 1–3 bintang', 'error');
          return;
        }
        try {
          await api(`/reports/${rep.id}/rating`, {
            method: 'POST',
            body: JSON.stringify({ rating, feedback }),
          });
          toast('Terima kasih atas penilaian Anda');
          await refreshAll();
          await openReportDetail(rep.id);
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    }

    const appealForm = document.getElementById('detail-appeal-form');
    if (appealForm) {
      const appealQueue = mountPhotoQueue(document.getElementById('detail-appeal-photo-queue'), { max: 3 });
      appealForm.onsubmit = async (e) => {
        e.preventDefault();
        const reason = document.getElementById('appeal-reason').value.trim();
        const files = appealQueue.getFiles();
        if (reason.length < 15) {
          toast('Alasan banding minimal 15 karakter', 'error');
          return;
        }
        if (files.length < 1) {
          toast('Wajib melampirkan 1–3 foto bukti banding', 'error');
          return;
        }
        const fd = new FormData();
        fd.append('reason', reason);
        for (const f of files) fd.append('photos', f);
        try {
          await api(`/reports/${rep.id}/appeal`, { method: 'POST', body: fd });
          toast('Banding rating berhasil dikirim ke Admin');
          await refreshAll();
          await openReportDetail(rep.id);
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    }

    const photoForm = document.getElementById('detail-photo-form');
    if (photoForm) {
      const remain = Math.max(1, 3 - (rep.photos || []).length);
      const addQueue = mountPhotoQueue(document.getElementById('detail-add-photo-queue'), { max: remain });
      photoForm.onsubmit = async (e) => {
        e.preventDefault();
        const files = addQueue.getFiles();
        if (!files.length) {
          toast('Pilih foto terlebih dahulu', 'error');
          return;
        }
        const fd = new FormData();
        for (const f of files) fd.append('photos', f);
        try {
          await api(`/reports/${rep.id}/photo`, { method: 'POST', body: fd });
          toast('Foto bukti berhasil ditambahkan');
          await refreshAll();
          await openReportDetail(rep.id);
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    }

    const editForm = document.getElementById('detail-edit-form');
    if (editForm) {
      editForm.onsubmit = async (e) => {
        e.preventDefault();
        try {
          await api(`/reports/${rep.id}`, {
            method: 'PUT',
            body: JSON.stringify({
              title: document.getElementById('edit-title').value,
              address: document.getElementById('edit-address').value,
              description: document.getElementById('edit-description').value,
            }),
          });
          toast('Laporan diperbarui');
          await refreshAll();
          await openReportDetail(rep.id);
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    }

    const delBtn = document.getElementById('detail-delete-btn');
    if (delBtn) {
      delBtn.onclick = async () => {
        if (!confirm(`Hapus laporan ${rep.ticket_code}?`)) return;
        try {
          await api(`/reports/${rep.id}`, { method: 'DELETE' });
          toast('Laporan dihapus');
          modal.classList.add('hidden');
          await refreshAll();
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    }
  } catch (err) {
    body.innerHTML = `<p class="text-sm text-rose-700">${esc(err.message)}</p>`;
  }
}

async function openProfileModal() {
  const modal = document.getElementById('profile-modal');
  const body = document.getElementById('profile-body');
  body.innerHTML = '<p class="text-sm text-slate-500">Memuat profil...</p>';
  modal.classList.remove('hidden');

  try {
    await loadCurrentProfile();
    const p = state.profile;
    const sum = p.summary || {};

    let summaryHTML = '';
    if (p.role === 'warga') {
      summaryHTML = `
        <div class="rounded-xl bg-slate-50 border border-slate-200 p-3.5 text-center">
          <p class="text-xs text-slate-500">Total Laporan Dikirim</p>
          <p class="text-xl font-extrabold text-slate-900 mt-0.5">${sum.reports_submitted ?? 0}</p>
        </div>
      `;
    } else if (p.role === 'admin') {
      summaryHTML = `
        <div class="grid grid-cols-2 gap-3">
          <div class="rounded-xl bg-slate-50 border border-slate-200 p-3.5 text-center">
            <p class="text-xs text-slate-500">Tindak Lanjut Anda</p>
            <p class="text-xl font-extrabold text-slate-900 mt-0.5">${sum.admin_actions ?? 0}</p>
          </div>
          <div class="rounded-xl bg-brand-50 border border-brand-100 p-3.5 text-center">
            <p class="text-xs text-brand-800">Petugas Aktif</p>
            <p class="text-xl font-extrabold text-brand-900 mt-0.5">${sum.active_staff_count ?? 0}</p>
          </div>
        </div>
      `;
    } else if (p.role === 'petugas') {
      summaryHTML = `
        <div class="grid grid-cols-3 gap-2.5 text-center">
          <div class="rounded-xl bg-slate-50 border border-slate-200 p-3">
            <p class="text-[11px] text-slate-500">Sedang Diproses</p>
            <p class="text-lg font-extrabold text-slate-900">${sum.active_tasks ?? 0}</p>
          </div>
          <div class="rounded-xl bg-emerald-50 border border-emerald-200/70 p-3">
            <p class="text-[11px] text-emerald-800">Penyelesaian</p>
            <p class="text-lg font-extrabold text-emerald-900">${sum.completion_rate ?? 0}%</p>
          </div>
          <div class="rounded-xl bg-amber-50 border border-amber-200/70 p-3">
            <p class="text-[11px] text-amber-800">Rating</p>
            <p class="text-lg font-extrabold text-amber-900">★ ${sum.avg_rating ?? 0}</p>
          </div>
        </div>
      `;
    }

    body.innerHTML = `
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="flex items-center gap-2">
            <h4 class="text-lg font-bold text-slate-900">${esc(p.name)}</h4>
            ${p.staff_code ? `<span class="px-2 py-0.5 rounded bg-brand-100 text-brand-900 font-mono text-xs font-bold">${esc(p.staff_code)}</span>` : ''}
          </div>
          <p class="text-xs text-slate-500 mt-0.5">${esc(p.email)} &middot; Role: <strong class="uppercase">${esc(p.role)}</strong></p>
        </div>
        ${p.role === 'petugas' ? `<span class="text-xs font-bold px-2.5 py-1 rounded-full ${p.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-600'}">${p.is_active ? 'Aktif' : 'Nonaktif'}</span>` : ''}
      </div>

      <dl class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs bg-slate-50 border border-slate-200/80 rounded-xl p-4">
        ${p.role === 'warga' ? `
          <div>
            <dt class="text-slate-500">NIK (Tersamar)</dt>
            <dd class="font-mono font-semibold text-slate-800 mt-0.5">${esc(p.nik_masked || '-')} ${p.nik_province ? `<span class="font-sans text-brand-700">(${esc(p.nik_province)})</span>` : ''}</dd>
          </div>
        ` : ''}
        <div>
          <dt class="text-slate-500">Nomor Kontak</dt>
          <dd class="font-semibold text-slate-800 mt-0.5">${esc(p.phone || '-')}</dd>
        </div>
        ${p.regency_name ? `
          <div>
            <dt class="text-slate-500">Wilayah Kerja</dt>
            <dd class="font-semibold text-slate-800 mt-0.5">${esc(p.regency_name)} (${esc(p.regency_code)})</dd>
          </div>
        ` : ''}
        ${p.role === 'petugas' && p.category_names && p.category_names.length ? `
          <div class="sm:col-span-2">
            <dt class="text-slate-500">Bidang Kategori</dt>
            <dd class="flex flex-wrap gap-1 mt-1">${p.category_names.map((c) => `<span class="px-2 py-0.5 rounded bg-brand-50 border border-brand-100 text-brand-800 text-[11px] font-semibold">${esc(c)}</span>`).join('')}</dd>
          </div>
        ` : ''}
        <div>
          <dt class="text-slate-500">Status Aktivitas</dt>
          <dd class="mt-0.5">${formatOnlineStatus(p.last_seen_at)}</dd>
        </div>
        <div>
          <dt class="text-slate-500">Bergabung Sejak</dt>
          <dd class="font-semibold text-slate-800 mt-0.5">${formatDate(p.created_at)}</dd>
        </div>
      </dl>

      ${summaryHTML}

      <form id="profile-update-form" class="space-y-3 pt-2 border-t border-slate-100">
        <h5 class="text-xs font-bold uppercase text-slate-600">Perbarui Profil</h5>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
          <input id="prof-name" type="text" required value="${esc(p.name)}" placeholder="Nama lengkap" class="rounded-lg border border-slate-300 px-3 py-2 text-sm" />
          <input id="prof-phone" type="text" value="${esc(p.phone || '')}" placeholder="Nomor HP" class="rounded-lg border border-slate-300 px-3 py-2 text-sm" />
        </div>
        ${p.role === 'petugas' ? `
          <label class="flex items-center gap-2 text-xs font-semibold text-slate-700">
            <input id="prof-active" type="checkbox" ${p.is_active ? 'checked' : ''} class="rounded border-slate-300 text-brand-700" />
            Status bertugas aktif (siap menerima penugasan baru)
          </label>
        ` : ''}
        <button type="submit" class="px-4 py-2 rounded-lg bg-brand-700 hover:bg-brand-800 text-white text-xs font-semibold">Simpan Profil</button>
      </form>

      <details class="rounded-xl border border-slate-200 p-3.5">
        <summary class="text-xs font-bold text-slate-700 cursor-pointer">Ganti Password</summary>
        <form id="profile-password-form" class="mt-3 space-y-2.5">
          <input id="prof-old-pass" type="password" required placeholder="Password lama" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
          <input id="prof-new-pass" type="password" required minlength="6" placeholder="Password baru (min. 6 karakter)" class="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm" />
          <button type="submit" class="px-4 py-2 rounded-lg bg-slate-900 hover:bg-slate-800 text-white text-xs font-semibold">Ubah Password</button>
        </form>
      </details>
    `;

    document.getElementById('profile-update-form').onsubmit = async (e) => {
      e.preventDefault();
      const payload = {
        name: document.getElementById('prof-name').value,
        phone: document.getElementById('prof-phone').value,
      };
      const act = document.getElementById('prof-active');
      if (act) payload.is_active = act.checked;
      try {
        await api('/auth/me', { method: 'PUT', body: JSON.stringify(payload) });
        toast('Profil diperbarui');
        await openProfileModal();
      } catch (err) {
        toast(err.message, 'error');
      }
    };

    document.getElementById('profile-password-form').onsubmit = async (e) => {
      e.preventDefault();
      try {
        await api('/auth/password', {
          method: 'PUT',
          body: JSON.stringify({
            old_password: document.getElementById('prof-old-pass').value,
            new_password: document.getElementById('prof-new-pass').value,
          }),
        });
        e.target.reset();
        toast('Password berhasil diubah');
      } catch (err) {
        toast(err.message, 'error');
      }
    };
  } catch (err) {
    body.innerHTML = `<p class="text-sm text-rose-700">${esc(err.message)}</p>`;
  }
}

async function renderStaffMonthly() {
  const month = Number(document.getElementById('staff-month-select').value);
  const year = Number(document.getElementById('staff-year-select').value);
  const statsEl = document.getElementById('staff-monthly-stats');
  const tbody = document.getElementById('staff-monthly-tbody');
  const periodLabel = document.getElementById('staff-monthly-period-label');

  periodLabel.textContent = month > 0 ? `${MONTH_NAMES[month]} ${year}` : `Tahun ${year}`;

  try {
    const res = await api(`/reports/assigned/monthly?month=${month}&year=${year}`);
    const d = res.data;
    statsEl.innerHTML = `
      <div class="rounded-xl bg-slate-50 border border-slate-200 p-3 text-center">
        <p class="text-[11px] text-slate-500">Total Tugas</p>
        <p class="text-lg font-extrabold text-slate-900">${d.total}</p>
      </div>
      <div class="rounded-xl bg-indigo-50 border border-indigo-200/70 p-3 text-center">
        <p class="text-[11px] text-indigo-800">Diproses</p>
        <p class="text-lg font-extrabold text-indigo-900">${d.active}</p>
      </div>
      <div class="rounded-xl bg-emerald-50 border border-emerald-200/70 p-3 text-center">
        <p class="text-[11px] text-emerald-800">Selesai</p>
        <p class="text-lg font-extrabold text-emerald-900">${d.resolved}</p>
      </div>
      <div class="rounded-xl bg-rose-50 border border-rose-200/70 p-3 text-center">
        <p class="text-[11px] text-rose-800">Ditolak</p>
        <p class="text-lg font-extrabold text-rose-900">${d.rejected}</p>
      </div>
      <div class="rounded-xl bg-brand-50 border border-brand-100 p-3 text-center">
        <p class="text-[11px] text-brand-800">Penyelesaian</p>
        <p class="text-lg font-extrabold text-brand-900">${d.completion_rate}%</p>
      </div>
      <div class="rounded-xl bg-amber-50 border border-amber-200/70 p-3 text-center">
        <p class="text-[11px] text-amber-800">Rating</p>
        <p class="text-lg font-extrabold text-amber-900">★ ${d.avg_rating}</p>
      </div>
    `;

    const list = d.reports || [];
    if (list.length === 0) {
      tbody.innerHTML = '<tr><td colspan="6" class="px-4 py-8 text-center text-sm text-slate-500">Tidak ada data tugas pada periode ini.</td></tr>';
      return;
    }

    tbody.innerHTML = list.map((r) => `
      <tr class="hover:bg-slate-50/80">
        <td class="px-4 py-3 text-xs text-slate-600 whitespace-nowrap">${formatDate(r.created_at)}</td>
        <td class="px-4 py-3 font-mono text-xs font-bold text-brand-700 whitespace-nowrap">${esc(r.ticket_code)}</td>
        <td class="px-4 py-3">
          <div class="font-semibold text-slate-900">${esc(r.title)}</div>
          <div class="text-xs text-slate-500">${esc(r.category_name)} &middot; ${esc(r.address)}</div>
        </td>
        <td class="px-4 py-3 whitespace-nowrap">${statusBadge(r.status)}</td>
        <td class="px-4 py-3 text-xs font-bold whitespace-nowrap">${r.rating ? `<span class="text-amber-600">★ ${r.rating}/5</span>` : '<span class="text-slate-400">-</span>'}</td>
        <td class="px-4 py-3 text-right whitespace-nowrap">
          <button type="button" data-monthly-open="${r.id}" class="px-3 py-1.5 rounded-lg bg-brand-50 hover:bg-brand-100 text-brand-800 text-xs font-semibold">Detail</button>
        </td>
      </tr>
    `).join('');

    tbody.querySelectorAll('[data-monthly-open]').forEach((btn) => {
      btn.onclick = () => openReportDetail(Number(btn.dataset.monthlyOpen));
    });
  } catch (err) {
    tbody.innerHTML = `<tr><td colspan="6" class="px-4 py-4 text-sm text-rose-700">${esc(err.message)}</td></tr>`;
  }
}

function switchStaffTab(tab) {
  state.staffTab = tab;
  document.getElementById('staff-panel-tasks').classList.toggle('hidden', tab !== 'tasks');
  document.getElementById('staff-panel-monthly').classList.toggle('hidden', tab !== 'monthly');
  document.querySelectorAll('[data-staff-tab]').forEach((b) => {
    const active = b.dataset.staffTab === tab;
    b.className = active
      ? 'staff-tab-btn px-3.5 py-2 rounded-lg text-xs sm:text-sm font-semibold bg-brand-700 text-white'
      : 'staff-tab-btn px-3.5 py-2 rounded-lg text-xs sm:text-sm font-semibold bg-white border border-slate-200 text-slate-600';
  });
  if (tab === 'monthly') renderStaffMonthly();
}

async function renderStaffView() {
  await loadCurrentProfile();
  const p = state.profile;
  const sum = p.summary || {};

  document.getElementById('staff-summary-card').innerHTML = `
    <div class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <div class="flex items-center gap-2">
            <span class="px-2.5 py-0.5 rounded bg-brand-100 text-brand-900 font-mono text-xs font-bold">${esc(p.staff_code || '')}</span>
            <h2 class="text-lg font-bold text-slate-900">${esc(p.name)}</h2>
          </div>
          <p class="text-xs text-slate-500 mt-1">Wilayah: ${esc(p.regency_name || '-')}</p>
        </div>
        <span class="text-xs font-bold px-2.5 py-1 rounded-full ${p.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-600'}">${p.is_active ? 'Tim Aktif' : 'Nonaktif'}</span>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2.5 text-center">
        <div class="px-3 py-2.5 rounded-xl bg-slate-50 border border-slate-200">
          <p class="text-[11px] text-slate-500">Total Tugas</p>
          <p class="text-base font-extrabold text-slate-900">${sum.total_assigned ?? 0}</p>
        </div>
        <div class="px-3 py-2.5 rounded-xl bg-indigo-50 border border-indigo-200/70">
          <p class="text-[11px] text-indigo-800">Diproses</p>
          <p class="text-base font-extrabold text-indigo-900">${sum.active_tasks ?? 0}</p>
        </div>
        <div class="px-3 py-2.5 rounded-xl bg-emerald-50 border border-emerald-200/70">
          <p class="text-[11px] text-emerald-800">Selesai</p>
          <p class="text-base font-extrabold text-emerald-900">${sum.resolved_tasks ?? 0}</p>
        </div>
        <div class="px-3 py-2.5 rounded-xl bg-rose-50 border border-rose-200/70">
          <p class="text-[11px] text-rose-800">Ditolak</p>
          <p class="text-base font-extrabold text-rose-900">${sum.rejected_tasks ?? 0}</p>
        </div>
        <div class="px-3 py-2.5 rounded-xl bg-brand-50 border border-brand-100">
          <p class="text-[11px] text-brand-800">Penyelesaian</p>
          <p class="text-base font-extrabold text-brand-900">${sum.completion_rate ?? 0}%</p>
        </div>
        <div class="px-3 py-2.5 rounded-xl bg-amber-50 border border-amber-200/70">
          <p class="text-[11px] text-amber-800">Rating</p>
          <p class="text-base font-extrabold text-amber-900">★ ${sum.avg_rating ?? 0}</p>
        </div>
      </div>
    </div>
  `;

  if (state.staffTab === 'monthly') {
    await renderStaffMonthly();
    return;
  }

  const listEl = document.getElementById('staff-tasks-list');
  const pgEl = document.getElementById('staff-pagination');
  try {
    const res = await api('/reports/assigned');
    let tasks = res.data || [];
    if (state.staffFilter === 'active') {
      tasks = tasks.filter((t) => t.status === 'verified' || t.status === 'in_progress');
    } else if (state.staffFilter === 'resolved') {
      tasks = tasks.filter((t) => t.status === 'resolved');
    }

    const totalPages = Math.max(1, Math.ceil(tasks.length / PAGE_SIZE));
    if (state.staffPage > totalPages) state.staffPage = 1;

    if (tasks.length === 0) {
      listEl.innerHTML = '<div class="md:col-span-2 bg-white border border-slate-200 rounded-2xl p-8 text-center text-sm text-slate-500">Belum ada tugas pada filter ini.</div>';
      renderPagination(pgEl, 1, 0, () => {});
      return;
    }

    const start = (state.staffPage - 1) * PAGE_SIZE;
    listEl.innerHTML = tasks.slice(start, start + PAGE_SIZE).map(renderReportCard).join('');
    listEl.querySelectorAll('[data-open-report]').forEach((btn) => {
      btn.onclick = () => openReportDetail(Number(btn.dataset.openReport));
    });
    renderPagination(pgEl, state.staffPage, tasks.length, (nextPage) => {
      state.staffPage = nextPage;
      renderStaffView();
    });
  } catch (err) {
    listEl.innerHTML = `<div class="md:col-span-2 text-sm text-rose-700">${esc(err.message)}</div>`;
  }
}

function getAdminReportQuery() {
  const params = new URLSearchParams();
  const search = document.getElementById('admin-filter-search')?.value.trim() || '';
  const reg = document.getElementById('admin-filter-regency')?.value || '';
  const cat = document.getElementById('admin-filter-category')?.value || '';
  const status = document.getElementById('admin-filter-status')?.value || '';
  const month = document.getElementById('admin-filter-month')?.value || '';
  const year = document.getElementById('admin-filter-year')?.value || '';
  if (search) params.set('search', search);
  if (reg) params.set('regency_id', reg);
  if (cat) params.set('category_id', cat);
  if (status) params.set('status', status);
  if (month) params.set('month', month);
  if (year) params.set('year', year);
  return params.toString() ? `?${params.toString()}` : '';
}

async function renderAdminView() {
  if (state.adminTab === 'reports') {
    const tbody = document.getElementById('admin-reports-tbody');
    const countEl = document.getElementById('admin-report-count');
    const pgEl = document.getElementById('admin-reports-pagination');
    try {
      const res = await api(`/reports${getAdminReportQuery()}`);
      const list = res.data || [];
      const totalPages = Math.max(1, Math.ceil(list.length / PAGE_SIZE));
      if (state.adminReportsPage > totalPages) state.adminReportsPage = 1;
      if (countEl) countEl.textContent = `Menampilkan ${list.length} pengaduan`;
      if (list.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5" class="px-4 py-8 text-center text-sm text-slate-500">Tidak ada pengaduan yang sesuai filter.</td></tr>';
        renderPagination(pgEl, 1, 0, () => {});
        return;
      }
      const start = (state.adminReportsPage - 1) * PAGE_SIZE;
      tbody.innerHTML = list.slice(start, start + PAGE_SIZE).map((r) => `
        <tr class="hover:bg-slate-50/80">
          <td class="px-4 py-3 font-mono text-xs font-bold text-brand-700 whitespace-nowrap">${esc(r.ticket_code)}</td>
          <td class="px-4 py-3">
            <div class="font-semibold text-slate-900">${esc(r.title)}</div>
            <div class="text-xs text-slate-500">${esc(r.regency_name)} &middot; ${esc(r.category_name)}</div>
          </td>
          <td class="px-4 py-3 text-xs text-slate-600 whitespace-nowrap">
            ${r.assigned_staff_code ? `<span class="font-mono font-bold text-indigo-700">${esc(r.assigned_staff_code)}</span><br/><span>${esc(r.assigned_name)}</span>` : '<span class="text-slate-400">Belum ditugaskan</span>'}
          </td>
          <td class="px-4 py-3 whitespace-nowrap space-y-1">
            <div>${statusBadge(r.status)}</div>
            ${r.rating ? `<div class="text-xs font-bold text-amber-600">★ ${r.rating}/5</div>` : ''}
          </td>
          <td class="px-4 py-3 text-right whitespace-nowrap">
            <button type="button" data-admin-open="${r.id}" class="px-3 py-1.5 rounded-lg bg-brand-50 hover:bg-brand-100 text-brand-800 text-xs font-semibold">Kelola</button>
          </td>
        </tr>
      `).join('');
      tbody.querySelectorAll('[data-admin-open]').forEach((btn) => {
        btn.onclick = () => openReportDetail(Number(btn.dataset.adminOpen));
      });
      renderPagination(pgEl, state.adminReportsPage, list.length, (nextPage) => {
        state.adminReportsPage = nextPage;
        renderAdminView();
      });
    } catch (err) {
      tbody.innerHTML = `<tr><td colspan="5" class="px-4 py-4 text-sm text-rose-700">${esc(err.message)}</td></tr>`;
    }
  } else if (state.adminTab === 'staff') {
    const tbody = document.getElementById('admin-staff-tbody');
    try {
      const res = await api('/admin/staff');
      const list = res.data || [];
      tbody.innerHTML = list.map((s) => `
        <tr class="hover:bg-slate-50/80">
          <td class="px-4 py-3">
            <span class="font-mono text-xs font-bold text-brand-700">${esc(s.staff_code)}</span>
            <div class="font-semibold text-slate-900">${esc(s.name)}</div>
            <div class="text-xs text-slate-500">${esc(s.email)}</div>
          </td>
          <td class="px-4 py-3 text-xs text-slate-700">
            <div class="font-semibold">${esc(s.regency_name || '-')}</div>
            <div class="flex flex-wrap gap-1 mt-1">
              ${(s.category_names || []).length
                ? s.category_names.map((c) => `<span class="px-1.5 py-0.5 rounded bg-slate-100 text-slate-600 text-[10px] font-medium">${esc(c)}</span>`).join('')
                : '<span class="text-[10px] text-slate-400">Semua bidang</span>'}
            </div>
          </td>
          <td class="px-4 py-3 text-xs">
            <span class="px-2 py-0.5 rounded-full font-bold ${s.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-600'}">${s.is_active ? 'Aktif' : 'Nonaktif'}</span>
            <div class="text-[11px] mt-1">${formatOnlineStatus(s.last_seen_at)}</div>
          </td>
          <td class="px-4 py-3 text-xs">
            <div class="font-semibold text-slate-800">Diproses: ${s.active_tasks} &middot; Selesai: ${s.resolved_tasks}</div>
            <div class="mt-1 flex items-center gap-2">
              <div class="w-20 h-1.5 bg-slate-200 rounded-full overflow-hidden">
                <div class="h-full bg-emerald-600" style="width:${Math.min(100, s.completion_rate)}%"></div>
              </div>
              <span class="font-bold text-emerald-800">${s.completion_rate}%</span>
              <span class="text-slate-400">(${s.resolved_tasks}/${s.total_assigned})</span>
            </div>
          </td>
          <td class="px-4 py-3 text-xs whitespace-nowrap">
            <span class="font-bold text-amber-600">★ ${s.avg_rating}</span>
            <span class="text-slate-500">(${s.rating_count})</span>
          </td>
          <td class="px-4 py-3 text-right whitespace-nowrap">
            <button type="button" data-toggle-staff="${s.id}" data-active="${s.is_active}" class="px-3 py-1.5 rounded-lg border border-slate-300 hover:bg-slate-100 text-xs font-semibold text-slate-700">
              ${s.is_active ? 'Nonaktifkan' : 'Aktifkan'}
            </button>
          </td>
        </tr>
      `).join('');

      tbody.querySelectorAll('[data-toggle-staff]').forEach((btn) => {
        btn.onclick = async () => {
          const next = btn.dataset.active !== 'true';
          try {
            await api(`/admin/staff/${btn.dataset.toggleStaff}`, {
              method: 'PATCH',
              body: JSON.stringify({ is_active: next }),
            });
            toast(`Petugas ${next ? 'diaktifkan' : 'dinonaktifkan'}`);
            renderAdminView();
          } catch (err) {
            toast(err.message, 'error');
          }
        };
      });
    } catch (err) {
      tbody.innerHTML = `<tr><td colspan="6" class="px-4 py-4 text-sm text-rose-700">${esc(err.message)}</td></tr>`;
    }
  } else if (state.adminTab === 'appeals') {
    const wrap = document.getElementById('admin-appeals-list');
    try {
      const res = await api('/admin/appeals');
      const list = res.data || [];
      if (list.length === 0) {
        wrap.innerHTML = '<div class="bg-white border border-slate-200 rounded-2xl p-8 text-center text-sm text-slate-500">Belum ada pengajuan banding rating dari petugas.</div>';
        return;
      }

      wrap.innerHTML = list.map((ap) => `
        <div class="bg-white border border-slate-200 rounded-2xl p-5 shadow-xs space-y-3">
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div>
              <span class="font-mono text-xs font-bold text-brand-700">${esc(ap.ticket_code)}</span>
              <h4 class="font-bold text-slate-900">${esc(ap.report_title)}</h4>
              <p class="text-xs text-slate-500">Petugas: <strong class="font-mono">${esc(ap.staff_code)}</strong> (${esc(ap.staff_name)}) &middot; Rating Warga: <strong class="text-amber-600">★ ${ap.report_rating}/5</strong></p>
            </div>
            <span class="text-xs font-bold px-2.5 py-1 rounded-full ${ap.status === 'pending' ? 'bg-amber-100 text-amber-900' : ap.status === 'approved' ? 'bg-emerald-100 text-emerald-900' : 'bg-rose-100 text-rose-900'}">${esc(APPEAL_LABEL[ap.status] || ap.status)}</span>
          </div>
          ${ap.report_feedback ? `<p class="text-xs bg-amber-50 border border-amber-200/70 rounded-lg px-3 py-2 text-amber-950"><strong>Ulasan Warga:</strong> "${esc(ap.report_feedback)}"</p>` : ''}
          <p class="text-sm text-slate-700"><strong>Alasan Banding:</strong> ${esc(ap.reason)}</p>
          ${renderPhotoGrid(ap.photos, 'Bukti Foto Banding Petugas')}
          ${ap.status === 'pending' ? `
            <div class="pt-3 border-t border-slate-100 flex flex-col sm:flex-row gap-2">
              <input type="text" data-appeal-note="${ap.id}" placeholder="Catatan keputusan admin..." class="flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm" />
              <button type="button" data-review-appeal="${ap.id}" data-decision="approved" class="px-4 py-2 rounded-lg bg-emerald-700 hover:bg-emerald-800 text-white text-xs font-semibold shrink-0">Setujui Banding</button>
              <button type="button" data-review-appeal="${ap.id}" data-decision="rejected" class="px-4 py-2 rounded-lg bg-rose-700 hover:bg-rose-800 text-white text-xs font-semibold shrink-0">Tolak Banding</button>
            </div>
          ` : `<p class="text-xs text-slate-500 pt-2 border-t border-slate-100">Ditinjau oleh ${esc(ap.reviewer_name || 'Admin')}: ${esc(ap.admin_note)}</p>`}
        </div>
      `).join('');

      wrap.querySelectorAll('[data-review-appeal]').forEach((btn) => {
        btn.onclick = async () => {
          const id = btn.dataset.reviewAppeal;
          const noteEl = wrap.querySelector(`[data-appeal-note="${id}"]`);
          try {
            await api(`/admin/appeals/${id}`, {
              method: 'PATCH',
              body: JSON.stringify({
                status: btn.dataset.decision,
                admin_note: noteEl ? noteEl.value.trim() : '',
              }),
            });
            toast('Keputusan banding tersimpan');
            renderAdminView();
          } catch (err) {
            toast(err.message, 'error');
          }
        };
      });
    } catch (err) {
      wrap.innerHTML = `<div class="text-sm text-rose-700">${esc(err.message)}</div>`;
    }
  } else if (state.adminTab === 'master') {
    const catList = document.getElementById('admin-categories-list');
    catList.innerHTML = state.categories.map((c) => `
      <li class="py-2.5 flex items-center justify-between gap-2">
        <div>
          <p class="font-semibold text-slate-800">${esc(c.name)}</p>
          <p class="text-xs text-slate-500">${esc(c.description || '-')}</p>
        </div>
        <button type="button" data-del-cat="${c.id}" class="text-xs font-semibold text-rose-600 hover:underline shrink-0">Hapus</button>
      </li>
    `).join('');
    catList.querySelectorAll('[data-del-cat]').forEach((btn) => {
      btn.onclick = async () => {
        try {
          await api(`/categories/${btn.dataset.delCat}`, { method: 'DELETE' });
          toast('Kategori dihapus');
          await loadMasterData();
          renderAdminView();
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    });

    const regList = document.getElementById('admin-regencies-list');
    regList.innerHTML = state.regencies.map((r) => `
      <li class="py-2 flex items-center justify-between gap-2">
        <div>
          <span class="font-mono text-xs font-bold text-brand-700 mr-1.5">${esc(r.code)}</span>
          <span class="font-semibold text-slate-800">${esc(r.name)}</span>
          <span class="ml-1.5 text-[11px] uppercase px-1.5 py-0.5 rounded bg-slate-100 text-slate-600">${esc(r.type)}</span>
        </div>
        <button type="button" data-del-reg="${r.id}" class="text-xs font-semibold text-rose-600 hover:underline shrink-0">Hapus</button>
      </li>
    `).join('');
    regList.querySelectorAll('[data-del-reg]').forEach((btn) => {
      btn.onclick = async () => {
        try {
          await api(`/regencies/${btn.dataset.delReg}`, { method: 'DELETE' });
          toast('Wilayah dihapus');
          await loadMasterData();
          renderAdminView();
        } catch (err) {
          toast(err.message, 'error');
        }
      };
    });
  }
}

function openAuthModal(tab = 'login') {
  const modal = document.getElementById('auth-modal');
  const loginForm = document.getElementById('login-form');
  const regForm = document.getElementById('register-form');
  const tabLogin = document.getElementById('tab-login');
  const tabReg = document.getElementById('tab-register');

  const isLogin = tab === 'login';
  loginForm.classList.toggle('hidden', !isLogin);
  regForm.classList.toggle('hidden', isLogin);
  tabLogin.className = isLogin
    ? 'px-3.5 py-1.5 rounded-md text-xs font-bold bg-white text-slate-900 shadow-xs'
    : 'px-3.5 py-1.5 rounded-md text-xs font-bold text-slate-600';
  tabReg.className = !isLogin
    ? 'px-3.5 py-1.5 rounded-md text-xs font-bold bg-white text-slate-900 shadow-xs'
    : 'px-3.5 py-1.5 rounded-md text-xs font-bold text-slate-600';

  modal.classList.remove('hidden');
}

async function refreshAll() {
  await Promise.all([loadStats(), loadReports()]);
  if (state.view === 'admin') await renderAdminView();
  if (state.view === 'staff') await renderStaffView();
}

function bindEvents() {
  document.querySelectorAll('[data-nav]').forEach((btn) => {
    btn.onclick = () => switchView(btn.dataset.nav);
  });
  document.querySelectorAll('[data-admin-tab]').forEach((btn) => {
    btn.onclick = () => switchAdminTab(btn.dataset.adminTab);
  });
  document.querySelectorAll('[data-staff-tab]').forEach((btn) => {
    btn.onclick = () => switchStaffTab(btn.dataset.staffTab);
  });
  document.getElementById('staff-monthly-apply-btn').onclick = renderStaffMonthly;
  document.getElementById('staff-month-select').value = String(new Date().getMonth() + 1);
  document.getElementById('staff-year-select').value = String(new Date().getFullYear());
  document.getElementById('staff-monthly-excel-btn').onclick = async () => {
    const month = document.getElementById('staff-month-select').value;
    const year = document.getElementById('staff-year-select').value;
    try {
      const res = await fetch(`${API_BASE}/reports/assigned/export/excel?month=${month}&year=${year}`, {
        headers: { Authorization: `Bearer ${state.token}` },
      });
      if (!res.ok) throw new Error('Gagal mengunduh rekap Excel');
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `rekap-tim-${year}-${String(month).padStart(2, '0')}.xlsx`;
      a.click();
      URL.revokeObjectURL(url);
      toast('Rekap Excel bulanan berhasil diunduh');
    } catch (err) {
      toast(err.message, 'error');
    }
  };
  document.querySelectorAll('[data-staff-filter]').forEach((btn) => {
    btn.onclick = () => {
      state.staffFilter = btn.dataset.staffFilter;
      state.staffPage = 1;
      document.querySelectorAll('[data-staff-filter]').forEach((b) => {
        const active = b === btn;
        b.className = active
          ? 'staff-filter-btn px-3 py-1.5 rounded-lg text-xs font-semibold bg-brand-700 text-white'
          : 'staff-filter-btn px-3 py-1.5 rounded-lg text-xs font-semibold bg-white border border-slate-300 text-slate-700';
      });
      renderStaffView();
    };
  });

  document.querySelectorAll('[data-close-modal]').forEach((btn) => {
    btn.onclick = () => document.getElementById(btn.dataset.closeModal).classList.add('hidden');
  });
  document.querySelectorAll('.modal-backdrop').forEach((bg) => {
    bg.addEventListener('click', (e) => {
      if (e.target === bg) bg.classList.add('hidden');
    });
  });
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      document.querySelectorAll('.modal-backdrop').forEach((m) => m.classList.add('hidden'));
    }
  });

  document.getElementById('tab-login').onclick = () => openAuthModal('login');
  document.getElementById('tab-register').onclick = () => openAuthModal('register');
  document.getElementById('gate-login-btn').onclick = () => openAuthModal('login');
  document.getElementById('gate-register-btn').onclick = () => openAuthModal('register');

  document.getElementById('demo-warga-btn').onclick = () => {
    document.getElementById('login-email').value = 'warga@maleoreport.id';
    document.getElementById('login-password').value = 'warga123';
  };
  document.getElementById('demo-petugas-btn').onclick = () => {
    document.getElementById('login-email').value = 'petugas.palu@maleoreport.id';
    document.getElementById('login-password').value = 'petugas123';
  };
  document.getElementById('demo-admin-btn').onclick = () => {
    document.getElementById('login-email').value = 'admin@maleoreport.id';
    document.getElementById('login-password').value = 'admin123';
  };

  document.getElementById('login-form').onsubmit = async (e) => {
    e.preventDefault();
    try {
      const res = await api('/auth/login', {
        method: 'POST',
        body: JSON.stringify({
          email: document.getElementById('login-email').value,
          password: document.getElementById('login-password').value,
        }),
      });
      state.token = res.data.token;
      localStorage.setItem('maleoreport_token', state.token);
      await loadCurrentProfile();
      document.getElementById('auth-modal').classList.add('hidden');
      toast(`Selamat datang, ${state.profile.name}`);
      await refreshAll();
    } catch (err) {
      toast(err.message, 'error');
    }
  };

  document.getElementById('register-form').onsubmit = async (e) => {
    e.preventDefault();
    try {
      const res = await api('/auth/register', {
        method: 'POST',
        body: JSON.stringify({
          nik: document.getElementById('reg-user-nik').value.trim(),
          name: document.getElementById('reg-user-name').value,
          email: document.getElementById('reg-user-email').value,
          phone: document.getElementById('reg-user-phone').value,
          password: document.getElementById('reg-user-password').value,
        }),
      });
      state.token = res.data.token;
      localStorage.setItem('maleoreport_token', state.token);
      await loadCurrentProfile();
      document.getElementById('auth-modal').classList.add('hidden');
      toast('Registrasi warga berhasil');
      await refreshAll();
    } catch (err) {
      toast(err.message, 'error');
    }
  };

  let searchTimer;
  document.getElementById('filter-search').oninput = () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      state.reportsPage = 1;
      loadReports();
    }, 250);
  };
  ['filter-regency', 'filter-category', 'filter-status', 'filter-month', 'filter-year'].forEach((id) => {
    document.getElementById(id).onchange = () => {
      state.reportsPage = 1;
      loadReports();
    };
  });

  const mineBtn = document.getElementById('toggle-mine-btn');
  mineBtn.onclick = () => {
    state.mineOnly = !state.mineOnly;
    state.reportsPage = 1;
    mineBtn.classList.toggle('bg-brand-700', state.mineOnly);
    mineBtn.classList.toggle('text-white', state.mineOnly);
    mineBtn.classList.toggle('border-brand-700', state.mineOnly);
    loadReports();
  };

  document.getElementById('reset-filter-btn').onclick = () => {
    document.getElementById('filter-search').value = '';
    document.getElementById('filter-regency').value = '';
    document.getElementById('filter-category').value = '';
    document.getElementById('filter-status').value = '';
    document.getElementById('filter-month').value = '';
    document.getElementById('filter-year').value = '';
    state.mineOnly = false;
    state.reportsPage = 1;
    mineBtn.classList.remove('bg-brand-700', 'text-white', 'border-brand-700');
    loadReports();
  };

  document.getElementById('quick-track-form').onsubmit = (e) => {
    e.preventDefault();
    const input = document.getElementById('quick-track-input');
    const code = input.value.trim();
    if (!code) return;
    input.value = '';
    document.getElementById('track-input').value = code;
    switchView('track');
    trackTicket(code);
  };
  document.getElementById('track-form').onsubmit = (e) => {
    e.preventDefault();
    trackTicket(document.getElementById('track-input').value);
  };
  document.querySelectorAll('[data-sample-ticket]').forEach((btn) => {
    btn.onclick = () => {
      document.getElementById('track-input').value = btn.dataset.sampleTicket;
      trackTicket(btn.dataset.sampleTicket);
    };
  });

  document.getElementById('create-regency').onchange = (e) => {
    const reg = state.regencies.find((r) => String(r.id) === e.target.value);
    if (reg) setCreateCoords(reg.center_lat, reg.center_lng, true);
  };

  document.getElementById('locate-gps-btn').onclick = () => {
    if (!navigator.geolocation) {
      toast('Browser tidak mendukung GPS, silakan klik titik di peta', 'error');
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setCreateCoords(pos.coords.latitude, pos.coords.longitude, true);
        toast('Lokasi GPS berhasil diambil');
      },
      () => toast('Izin GPS ditolak, silakan klik titik lokasi di peta', 'error'),
      { enableHighAccuracy: true, timeout: 8000 }
    );
  };

  state.createPhotoQueue = mountPhotoQueue(document.getElementById('create-photo-queue'), { max: 3 });

  document.getElementById('create-report-form').onreset = () => {
    state.createPhotoQueue?.clear();
  };

  document.getElementById('create-report-form').onsubmit = async (e) => {
    e.preventDefault();
    const files = state.createPhotoQueue ? state.createPhotoQueue.getFiles() : [];
    if (files.length < 1 || files.length > 3) {
      toast('Wajib mengunggah minimal 1 dan maksimal 3 foto bukti', 'error');
      return;
    }
    const lat = document.getElementById('create-lat').value;
    const lng = document.getElementById('create-lng').value;
    if (!lat || !lng) {
      toast('Titik lokasi wajib ditentukan di peta', 'error');
      return;
    }

    const btn = document.getElementById('create-submit-btn');
    btn.disabled = true;
    btn.textContent = 'Mengirim...';

    try {
      const fd = new FormData();
      fd.append('title', document.getElementById('create-title').value);
      fd.append('category_id', document.getElementById('create-category').value);
      fd.append('regency_id', document.getElementById('create-regency').value);
      fd.append('address', document.getElementById('create-address').value);
      fd.append('description', document.getElementById('create-description').value);
      fd.append('latitude', lat);
      fd.append('longitude', lng);
      for (const f of files) fd.append('photos', f);

      const created = await api('/reports', { method: 'POST', body: fd });
      const report = created.data;
      e.target.reset();
      state.createPhotoQueue?.clear();
      toast(`Laporan terkirim! Kode tiket: ${report.ticket_code}`);
      await refreshAll();
      document.getElementById('track-input').value = report.ticket_code;
      switchView('track');
      await trackTicket(report.ticket_code);
    } catch (err) {
      toast(err.message, 'error');
    } finally {
      btn.disabled = false;
      btn.textContent = 'Kirim Laporan';
    }
  };

  let adminSearchTimer;
  document.getElementById('admin-filter-search').oninput = () => {
    clearTimeout(adminSearchTimer);
    adminSearchTimer = setTimeout(() => {
      state.adminReportsPage = 1;
      renderAdminView();
    }, 250);
  };
  ['admin-filter-regency', 'admin-filter-category', 'admin-filter-status', 'admin-filter-month', 'admin-filter-year'].forEach((id) => {
    document.getElementById(id).onchange = () => {
      state.adminReportsPage = 1;
      renderAdminView();
    };
  });
  document.getElementById('admin-reset-filter-btn').onclick = () => {
    document.getElementById('admin-filter-search').value = '';
    document.getElementById('admin-filter-regency').value = '';
    document.getElementById('admin-filter-category').value = '';
    document.getElementById('admin-filter-status').value = '';
    document.getElementById('admin-filter-month').value = '';
    document.getElementById('admin-filter-year').value = '';
    state.adminReportsPage = 1;
    renderAdminView();
  };

  document.getElementById('staff-refresh-btn').onclick = renderStaffView;
  document.getElementById('admin-refresh-btn').onclick = renderAdminView;

  document.getElementById('admin-export-excel-btn').onclick = async () => {
    try {
      const res = await fetch(`${API_BASE}/reports/export/excel${getAdminReportQuery()}`, {
        headers: { Authorization: `Bearer ${state.token}` },
      });
      if (!res.ok) throw new Error('Gagal mengunduh rekap Excel');
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'maleoreport-rekap.xlsx';
      a.click();
      URL.revokeObjectURL(url);
      toast('Rekap Excel (.xlsx) berhasil diunduh');
    } catch (err) {
      toast(err.message, 'error');
    }
  };

  document.getElementById('admin-export-btn').onclick = async () => {
    try {
      const res = await fetch(`${API_BASE}/reports/export${getAdminReportQuery()}`, {
        headers: { Authorization: `Bearer ${state.token}` },
      });
      if (!res.ok) throw new Error('Gagal export laporan');
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'maleoreport-export.json';
      a.click();
      URL.revokeObjectURL(url);
      toast('Rekap JSON berhasil diunduh');
    } catch (err) {
      toast(err.message, 'error');
    }
  };

  document.getElementById('admin-create-staff-form').onsubmit = async (e) => {
    e.preventDefault();
    const categoryIDs = Array.from(document.querySelectorAll('input[name="staff-category-id"]:checked'))
      .map((el) => Number(el.value));
    if (categoryIDs.length === 0) {
      toast('Pilih minimal 1 bidang kategori yang ditangani tim', 'error');
      return;
    }
    try {
      const res = await api('/admin/staff', {
        method: 'POST',
        body: JSON.stringify({
          name: document.getElementById('staff-name-input').value,
          email: document.getElementById('staff-email-input').value,
          password: document.getElementById('staff-password-input').value,
          phone: document.getElementById('staff-phone-input').value,
          regency_id: Number(document.getElementById('staff-regency-input').value),
          category_ids: categoryIDs,
        }),
      });
      e.target.reset();
      toast(`Tim ${res.data.staff_code} berhasil ditambahkan`);
      renderAdminView();
    } catch (err) {
      toast(err.message, 'error');
    }
  };

  document.getElementById('admin-category-form').onsubmit = async (e) => {
    e.preventDefault();
    try {
      await api('/categories', {
        method: 'POST',
        body: JSON.stringify({
          name: document.getElementById('cat-name-input').value,
          description: document.getElementById('cat-desc-input').value,
        }),
      });
      e.target.reset();
      toast('Kategori ditambahkan');
      await loadMasterData();
      renderAdminView();
    } catch (err) {
      toast(err.message, 'error');
    }
  };

  document.getElementById('admin-regency-form').onsubmit = async (e) => {
    e.preventDefault();
    try {
      await api('/regencies', {
        method: 'POST',
        body: JSON.stringify({
          code: document.getElementById('reg-code-input').value.trim().toUpperCase(),
          name: document.getElementById('reg-name-input').value,
          type: document.getElementById('reg-type-input').value,
        }),
      });
      e.target.reset();
      toast('Wilayah ditambahkan');
      await loadMasterData();
      renderAdminView();
    } catch (err) {
      toast(err.message, 'error');
    }
  };
}

async function init() {
  bindEvents();
  switchView('reports');
  const ok = await checkHealth();
  if (!ok) {
    renderAuthUI();
    return;
  }
  await Promise.all([loadCurrentProfile(), loadMasterData(), loadStats()]);
  await loadReports();
}

init();
