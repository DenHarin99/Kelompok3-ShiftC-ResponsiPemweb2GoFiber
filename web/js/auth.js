const Auth = {
  user: () => JSON.parse(localStorage.getItem("user") || "null"),
  save(token, user) { localStorage.setItem("token", token); localStorage.setItem("user", JSON.stringify(user)); },
  clear() { localStorage.removeItem("token"); localStorage.removeItem("user"); },
  isAdmin: () => (Auth.user() || {}).role === "admin",
};

function renderNav() {
  const u = Auth.user();
  const route = location.hash.replace("#/", "");
  document.getElementById("nav").innerHTML = u
    ? `<div class="brand"><span class="brand-mark">✦</span><span>Inventaris Lab</span></div>
       <a class="${route === "dashboard" || route === "" ? "active" : ""}" href="#/dashboard">Dashboard</a>
       <a class="${route === "kategori" ? "active" : ""}" href="#/kategori">Kategori</a>
       <a class="${route === "barang" ? "active" : ""}" href="#/barang">Barang</a>
       <a class="${route === "peminjaman" ? "active" : ""}" href="#/peminjaman">Peminjaman</a>
       <span class="sp"></span><span class="nav-user">${u.nama || "Pengguna"} <span class="role-pill">${u.role || "user"}</span></span><a href="#" id="logout">Keluar ↗</a>`
    : `<div class="brand"><span class="brand-mark">✦</span><span>Inventaris Lab</span></div><span class="sp"></span><a href="#/login">Masuk</a><a href="#/register">Daftar</a>`;
  const lo = document.getElementById("logout");
  if (lo) lo.onclick = (e) => { e.preventDefault(); Auth.clear(); location.hash = "#/login"; };
}

function authPage(mode) {
  const reg = mode === "register";
  document.getElementById("app").innerHTML = `
    <section class="auth-shell">
      <aside class="auth-aside">
        <div><div class="brand"><span class="brand-mark">✦</span><span>Inventaris Lab</span></div>
        <h2>Kelola inventaris laboratorium dengan lebih teratur.</h2>
        <p>Satu tempat untuk mencatat barang, mengelola kategori, dan memantau peminjaman.</p></div>
        <div class="auth-feature">● Pencatatan inventaris terpusat<br>● Kontrol akses admin dan pengguna<br>● Riwayat peminjaman lebih tertata</div>
      </aside>
      <div class="auth-form">
        <div class="eyebrow">${reg ? "Buat akun baru" : "Portal laboratorium"}</div>
        <h2>${reg ? "Daftar akun" : "Selamat datang kembali"}</h2>
        <p class="subtitle">${reg ? "Lengkapi data berikut untuk mulai menggunakan aplikasi." : "Masuk menggunakan akun yang sudah terdaftar."}</p>
        <form id="f">
          ${reg ? `<label>Nama lengkap</label><input name="nama" autocomplete="name" placeholder="Nama kamu" required><div class="err" data-e="nama"></div>` : ""}
          <label>Email</label><input name="email" type="email" autocomplete="email" placeholder="nama@email.com" required><div class="err" data-e="email"></div>
          <label>Kata sandi</label><input name="password" type="password" autocomplete="${reg ? "new-password" : "current-password"}" placeholder="${reg ? "Minimal 8 karakter" : "Masukkan kata sandi"}" required><div class="err" data-e="password"></div>
          <button id="btn">${reg ? "Buat akun" : "Masuk ke aplikasi"}</button>
        </form>
        <p class="auth-switch">${reg ? "Sudah punya akun?" : "Belum memiliki akun?"} <a href="#/${reg ? "login" : "register"}">${reg ? "Masuk" : "Daftar sekarang"}</a></p>
      </div>
    </section>`;
  document.getElementById("f").onsubmit = async (e) => {
    e.preventDefault();
    const btn = document.getElementById("btn");
    btn.disabled = true; btn.textContent = "Memproses...";
    document.querySelectorAll(".err").forEach((x) => (x.textContent = ""));
    const body = Object.fromEntries(new FormData(e.target));
    try {
      if (reg) {
        await Api.post("/auth/register", body);
        toast("Registrasi berhasil, silakan masuk");
        location.hash = "#/login";
      } else {
        const r = await Api.post("/auth/login", body);
        Auth.save(r.data.token, r.data.user);
        toast("Login berhasil");
        location.hash = "#/dashboard";
      }
    } catch (err) {
      toast(err.message || "Gagal", false);
      Object.entries(err.errors || {}).forEach(([k, v]) => {
        const el = document.querySelector(`[data-e="${k}"]`);
        if (el) el.textContent = v;
      });
    } finally { btn.disabled = false; btn.textContent = reg ? "Buat akun" : "Masuk ke aplikasi"; }
  };
}
