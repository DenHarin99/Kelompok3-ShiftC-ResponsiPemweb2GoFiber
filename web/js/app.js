const RESOURCES = {
  kategori: {
    title: "Kategori", eyebrow: "Master data", description: "Kelola pengelompokan barang laboratorium.",
    path: "/kategori", writeAdminOnly: true, modAdminOnly: true,
    fields: [{ name: "nama", label: "Nama kategori" }, { name: "deskripsi", label: "Deskripsi" }],
    columns: [{ key: "nama", label: "Nama kategori" }, { key: "deskripsi", label: "Deskripsi" }],
  },
  barang: {
    title: "Barang", eyebrow: "Inventaris", description: "Pantau stok dan kelola seluruh barang laboratorium.",
    path: "/barang", writeAdminOnly: true, modAdminOnly: true,
    fields: [
      { name: "kode", label: "Kode barang" }, { name: "nama", label: "Nama barang" },
      { name: "stok", label: "Stok tersedia", type: "number" },
      { name: "kategori_id", label: "Kategori", type: "select", source: "/kategori", optLabel: "nama" },
    ],
    columns: [{ key: "kode", label: "Kode" }, { key: "nama", label: "Nama barang" }, { key: "stok", label: "Stok" },
      { label: "Kategori", render: (r) => (r.kategori || {}).nama || "-" }],
  },
  peminjaman: {
    title: "Peminjaman", eyebrow: "Transaksi", description: "Catat peminjaman dan pantau status pengembalian barang.",
    path: "/peminjaman", writeAdminOnly: false, writeUserOnly: true, modAdminOnly: true,
    editable: false, statusToggle: true,
    fields: [
      { name: "barang_id", label: "Pilih barang", type: "select", source: "/barang", optLabel: "nama" },
      { name: "jumlah", label: "Jumlah", type: "number" }, { name: "catatan", label: "Catatan (opsional)" },
    ],
    columns: [{ label: "Peminjam", render: (r) => (r.user || {}).nama || "-" },
      { label: "Barang", render: (r) => (r.barang || {}).nama || "-" },
      { key: "jumlah", label: "Jumlah" }, { key: "status", label: "Status", render: (r) => `<span class="status-pill ${r.status === "dikembalikan" ? "returned" : ""}">${r.status === "dikembalikan" ? "Dikembalikan" : "Dipinjam"}</span>` }],
  },
};

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, (ch) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
  }[ch]));
}

async function dashboardPage() {
  const app = document.getElementById("app");
  const user = Auth.user() || {};
  app.innerHTML = `
    <section class="page-heading">
      <div><div class="eyebrow">Ringkasan aplikasi</div><h1>Selamat datang, ${escapeHTML(user.nama || "Pengguna")}.</h1>
      <p class="subtitle">Pantau inventaris dan aktivitas peminjaman laboratorium dari satu tempat.</p></div>
    </section>
    <section class="stats-grid" id="stats">
      <div class="stat-card"><div class="stat-top">Kategori <span class="stat-icon">▦</span></div><div class="stat-value">—</div><div class="stat-note">Memuat data...</div></div>
      <div class="stat-card"><div class="stat-top">Barang terdaftar <span class="stat-icon">▣</span></div><div class="stat-value">—</div><div class="stat-note">Memuat data...</div></div>
      <div class="stat-card"><div class="stat-top">Peminjaman <span class="stat-icon">⇄</span></div><div class="stat-value">—</div><div class="stat-note">Memuat data...</div></div>
    </section>
    <section class="card">
      <div class="card-head"><div><h3>Akses cepat</h3><p class="subtitle">Pilih modul yang ingin kamu buka.</p></div></div>
      <div class="quick-grid">
        <a class="quick-link" href="#/barang"><span class="quick-icon">▣</span><span><strong>Data barang</strong><small>Lihat stok dan inventaris</small></span></a>
        <a class="quick-link" href="#/kategori"><span class="quick-icon">▦</span><span><strong>Kategori</strong><small>Kelola kategori barang</small></span></a>
        <a class="quick-link" href="#/peminjaman"><span class="quick-icon">⇄</span><span><strong>Peminjaman</strong><small>Catat dan pantau transaksi</small></span></a>
      </div>
    </section>
    <section class="card">
      <div class="card-head"><div><h3>Informasi akun</h3><p class="subtitle">Ringkasan sesi yang sedang digunakan.</p></div></div>
      <div class="row"><div><span class="subtitle">Nama</span><br><strong>${escapeHTML(user.nama || "-")}</strong></div>
      <div><span class="subtitle">Email</span><br><strong>${escapeHTML(user.email || "-")}</strong></div>
      <div><span class="subtitle">Hak akses</span><br><strong>${escapeHTML(user.role || "user")}</strong></div></div>
    </section>`;
  try {
    const [k, b, p] = await Promise.all([
      Api.get("/kategori?page=1&limit=1"), Api.get("/barang?page=1&limit=1"), Api.get("/peminjaman?page=1&limit=1")
    ]);
    const vals = [
      { label: "Kategori tersedia", total: k.meta?.total ?? 0 },
      { label: "Barang terdaftar", total: b.meta?.total ?? 0 },
      { label: user.role === "admin" ? "Seluruh transaksi" : "Peminjaman saya", total: p.meta?.total ?? 0 },
    ];
    document.getElementById("stats").innerHTML = vals.map((v, i) => `
      <div class="stat-card"><div class="stat-top">${v.label}<span class="stat-icon">${["▦","▣","⇄"][i]}</span></div>
      <div class="stat-value">${Number(v.total).toLocaleString("id-ID")}</div>
      <div class="stat-note">Data tercatat di sistem</div></div>`).join("");
  } catch {
    document.getElementById("stats").innerHTML = `<div class="card" style="grid-column:1/-1;color:#bd3b45">Ringkasan belum dapat dimuat. Periksa koneksi API.</div>`;
  }
}

function router() {
  renderNav();
  const route = location.hash.replace("#/", "");
  if (route === "login") return authPage("login");
  if (route === "register") return authPage("register");
  if (!Api.token()) { location.hash = "#/login"; return; }
  if (route === "" || route === "dashboard") return dashboardPage();
  if (RESOURCES[route]) return crudPage(RESOURCES[route]);
  location.hash = "#/dashboard";
}
window.addEventListener("hashchange", router);
router();

