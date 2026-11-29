// Renderer CRUD generik berbasis konfigurasi resource.
function crudPage(cfg) {
  const app = document.getElementById("app");
  const state = { page: 1, q: "", editId: null, rows: [] };
  const canWrite = cfg.writeUserOnly
    ? !Auth.isAdmin()
    : cfg.writeAdminOnly
      ? Auth.isAdmin()
      : true;
  const canMod = cfg.modAdminOnly ? Auth.isAdmin() : true;
  const safe = (v) => String(v ?? "").replace(/[&<>"']/g, (ch) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
  }[ch]));

  app.innerHTML = `
    <section class="page-heading"><div><div class="eyebrow">${cfg.eyebrow || "Manajemen data"}</div>
      <h1>${cfg.title}</h1><p class="subtitle">${cfg.description || ""}</p></div></section>
    <section class="card form-card" id="form-card" ${canWrite ? "" : "hidden"}>
      <div class="card-head"><div><h3 id="ft">Tambah ${cfg.title}</h3><p class="subtitle">Isi informasi dengan benar sebelum menyimpan.</p></div></div>
      <form id="f"><div class="form-grid" id="fields"></div>
        <div class="form-actions"><button id="btn">Simpan data</button><button type="button" class="ghost" id="cancel" hidden>Batal</button></div>
      </form>
    </section>
    <section class="card">
      <div class="card-head"><div><h3>Daftar ${cfg.title}</h3><p class="subtitle">Gunakan pencarian untuk menemukan data lebih cepat.</p></div>
        <span class="status-pill" id="count-label">Memuat data</span></div>
      <div class="search-row"><input id="q" placeholder="Cari ${cfg.title.toLowerCase()}..." aria-label="Cari ${cfg.title}"><button id="sr">Cari</button></div>
      <div id="list" class="loading-state">Memuat data...</div><div class="pagination" id="pg"></div>
    </section>`;

  const form = document.getElementById("f");
  const opts = {};
  const fieldHtml = (f) => `<div><label>${safe(f.label)}</label>` + (f.type === "select"
    ? `<select name="${safe(f.name)}"><option value="">-- pilih --</option>${(opts[f.name] || []).map((o) => `<option value="${safe(o.id)}">${safe(o[f.optLabel])}</option>`).join("")}</select>`
    : `<input name="${safe(f.name)}" type="${safe(f.type || "text")}" ${f.type === "number" ? 'min="0" step="1"' : ""} placeholder="Masukkan ${safe(f.label.toLowerCase())}">`) + `<div class="err" data-e="${safe(f.name)}"></div></div>`;

  (async () => {
    for (const f of cfg.fields.filter((f) => f.type === "select")) {
      try { opts[f.name] = (await Api.get(f.source + "?limit=100")).data; } catch { opts[f.name] = []; }
    }
   
document.getElementById("fields").innerHTML = cfg.fields.map(fieldHtml).join("");

// Validasi angka negatif.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});


// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});

// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});

// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});

// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});

// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});

// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});

// Validasi angka negatif secara langsung saat pengguna mengetik.
cfg.fields.forEach((f) => {
  if (f.type !== "number") return;

  const input = form.elements[f.name];
  if (!input) return;

  input.addEventListener("input", () => {
    if (input.value !== "" && Number(input.value) < 0) {
      input.value = "0";
    }
  });
});
  })();

  const setErr = (errs) => Object.entries(errs || {}).forEach(([k, v]) => {
    const el = document.querySelector(`[data-e="${k}"]`); if (el) el.textContent = v;
  });

  async function load() {
    const list = document.getElementById("list");
    list.className = "loading-state"; list.textContent = "Memuat data...";
    try {
      const r = await Api.get(`${cfg.path}?page=${state.page}&limit=5&q=${encodeURIComponent(state.q)}`);
      state.rows = r.data || [];
      const rowsHtml = state.rows.map((row) => `<tr>${cfg.columns.map((c) => `<td>${c.render ? c.render(row) : safe(row[c.key])}</td>`).join("")}
        <td>
          <button class="ghost" data-detail="${safe(row.id)}">Detail</button>
          ${canMod && cfg.editable !== false ? `<button data-edit="${safe(row.id)}">Edit</button> ` : ""}
          ${cfg.statusToggle && canMod ? `<button class="ghost" data-toggle="${safe(row.id)}">${row.status === "dipinjam" ? "Tandai kembali" : "Tandai dipinjam"}</button> ` : ""}
          ${canMod ? `<button class="danger" data-del="${safe(row.id)}">Hapus</button>` : ""}
        </td></tr>`).join("");
      list.className = "";
      list.innerHTML = state.rows.length ? `<div class="table-wrap"><table><thead><tr>${cfg.columns.map((c) => `<th>${safe(c.label)}</th>`).join("")}<th>Aksi</th></tr></thead><tbody>${rowsHtml}</tbody></table></div>`
        : `<div class="empty-state"><div class="empty-icon">⌕</div><strong>Belum ada data</strong><br><span>Data akan muncul setelah ditambahkan.</span></div>`;
      document.getElementById("count-label").textContent = `${Number(r.meta?.total || 0).toLocaleString("id-ID")} data`;
      const last = Math.max(1, Math.ceil((r.meta?.total || 0) / (r.meta?.limit || 5)));
      document.getElementById("pg").innerHTML = `<button class="ghost" id="prev" ${state.page <= 1 ? "disabled" : ""}>Sebelumnya</button>
        <span>Halaman ${state.page} dari ${last}</span><button class="ghost" id="next" ${state.page >= last ? "disabled" : ""}>Berikutnya</button>`;
      document.getElementById("prev").onclick = () => { if (state.page > 1) { state.page--; load(); } };
      document.getElementById("next").onclick = () => { if (state.page < last) { state.page++; load(); } };
    } catch (e) { list.className = "empty-state"; list.textContent = "Gagal memuat data: " + (e.message || "Periksa koneksi API."); }
  }

  const reset = () => {
    form.reset(); state.editId = null;
    document.getElementById("ft").textContent = "Tambah " + cfg.title;
    document.getElementById("btn").textContent = "Simpan data";
    document.getElementById("cancel").hidden = true;
  };
  document.getElementById("cancel").onclick = reset;
  document.getElementById("sr").onclick = () => { state.q = document.getElementById("q").value; state.page = 1; load(); };
  document.getElementById("q").addEventListener("keydown", (e) => { if (e.key === "Enter") { e.preventDefault(); document.getElementById("sr").click(); } });

  document.getElementById("list").addEventListener("click", async (e) => {
    const { edit, del, toggle, detail } = e.target.dataset || {};
        if (detail) {
      try {
        const result = await Api.get(`${cfg.path}/${detail}`);
        const data = result.data || {};

        const labelMap = {
          id: "ID",
          nama: "Nama",
          nama_barang: "Nama Barang",
          nama_kategori: "Nama Kategori",
          kategori_id: "ID Kategori",
          barang_id: "ID Barang",
          user_id: "ID Peminjam",
          jumlah: "Jumlah",
          stok: "Stok Tersedia",
          status: "Status",
          catatan: "Catatan",
          email: "Email",
          role: "Hak Akses",
          created_at: "Dibuat Pada",
          updated_at: "Diperbarui Pada",
          deleted_at: "Dihapus Pada",
        };

        function formatLabel(key) {
          return labelMap[key] ||
            key.replace(/_/g, " ").replace(/\b\w/g, c => c.toUpperCase());
        }

        
       
        function formatValue(key, value) {
          if (value === null || value === undefined || value === "") {
            return "-";
          }

          if (typeof value === "boolean") {
            return value ? "Ya" : "Tidak";
          }

          if (key === "status") {
            const statuses = {
              dipinjam: "Dipinjam",
              dikembalikan: "Dikembalikan",
              tersedia: "Tersedia",
              admin: "Administrator",
              user: "Pengguna",
            };

            return statuses[value] || value;
          }

          if (
            typeof value === "string" &&
            /^\d{4}-\d{2}-\d{2}T/.test(value)
          ) {
            const year = Number(value.substring(0, 4));

            if (year <= 1) {
              return "-";
            }

            const date = new Date(value);

            if (!Number.isNaN(date.getTime())) {
              return date.toLocaleString("id-ID", {
                dateStyle: "medium",
                timeStyle: "short",
              });
            }
          }

          return String(value);
        }



        function isEmptyRelation(obj) {
          if (!obj || typeof obj !== "object" || Array.isArray(obj)) {
            return true;
          }

          return Object.entries(obj).every(([key, value]) => {
            if (key === "deleted_at" || value === null || value === undefined || value === "") {
              return true;
            }

            if (typeof value === "object") {
              return isEmptyRelation(value);
            }

            if (typeof value === "number" && value === 0) {
              return true;
            }

            if (
              typeof value === "string" &&
              value.startsWith("0001-01-01")
            ) {
              return true;
            }

            return false;
          });
        }

        function renderDetailRows(obj) {
          return Object.entries(obj)
            .filter(([key]) => key !== "deleted_at")
            .map(([key, value]) => {
              const label = formatLabel(key);

              if (value && typeof value === "object" && !Array.isArray(value)) {
              // Sembunyikan relasi yang seluruh datanya kosong.
              if (isEmptyRelation(value)) {
                return "";
              }

              return `
                <div style="
                  padding: 14px 0;
                  border-bottom: 1px solid #e5e7eb;
                ">
                  <div style="
                    font-weight: 700;
                    color: #334155;
                    margin-bottom: 8px;
                  ">${safe(label)}</div>

                  <div style="
                    padding-left: 14px;
                    border-left: 3px solid #dbeafe;
                  ">
                    ${renderDetailRows(value)}
                  </div>
                </div>
              `;
            }

              const displayValue = Array.isArray(value)
                ? value.map(item => String(item)).join(", ")
                : formatValue(key, value);

              return `
                <div style="
                  display: grid;
                  grid-template-columns: minmax(120px, 1fr) minmax(0, 1.5fr);
                  gap: 16px;
                  padding: 13px 4px;
                  border-bottom: 1px solid #e5e7eb;
                ">
                  <span style="color: #64748b;">
                    ${safe(label)}
                  </span>

                  <span style="
                    font-weight: 600;
                    color: #1e293b;
                    text-align: right;
                    overflow-wrap: anywhere;
                  ">
                    ${safe(displayValue)}
                  </span>
                </div>
              `;
            })
            .join("");
        }
        const detailRows = renderDetailRows(data);

        const modal = document.createElement("div");
        modal.style.cssText = `
          position:fixed;inset:0;background:rgba(0,0,0,.5);
          display:flex;align-items:center;justify-content:center;
          z-index:9999;padding:20px;
        `;

        modal.innerHTML = `
        <div style="
          background: #ffffff;
          color: #1e293b;
          padding: 26px;
          border-radius: 18px;
          width: 100%;
          max-width: 580px;
          max-height: 85vh;
          overflow-y: auto;
          box-shadow: 0 20px 60px rgba(0,0,0,.2);
        ">
          <div style="
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            gap: 16px;
            padding-bottom: 18px;
            border-bottom: 1px solid #e5e7eb;
            margin-bottom: 8px;
          ">
            <div>
              <h2 style="margin: 0 0 6px; font-size: 22px;">
                Detail ${safe(cfg.title)}
              </h2>
              <p style="margin: 0; color: #64748b; font-size: 13px;">
                Informasi lengkap data ${safe(cfg.title.toLowerCase())}
              </p>
            </div>

            <button
              type="button"
              id="close-detail"
              style="
                border: 0;
                background: #f1f5f9;
                color: #334155;
                padding: 9px 15px;
                border-radius: 9px;
                cursor: pointer;
                font-weight: 600;
              "
            >
              Tutup
            </button>
          </div>

          <div style="padding-top: 5px;">
            ${detailRows}
          </div>
        </div>
      `;

        document.body.appendChild(modal);

        modal.querySelector("#close-detail").onclick = () => modal.remove();
        modal.onclick = (event) => {
          if (event.target === modal) modal.remove();
        };
      } catch (err) {
        toast(err.message || "Gagal memuat detail", false);
      }
    }
    if (edit) {
      const row = state.rows.find((r) => r.id == edit);
      if (!row) return;
      state.editId = edit;
      cfg.fields.forEach((f) => { if (form.elements[f.name]) form.elements[f.name].value = row[f.name] ?? ""; });
      document.getElementById("ft").textContent = "Edit " + cfg.title;
      document.getElementById("btn").textContent = "Simpan perubahan";
      document.getElementById("cancel").hidden = false;
      document.getElementById("form-card").scrollIntoView({ behavior: "smooth", block: "start" });
    }
    if (toggle) {
      const row = state.rows.find((r) => r.id == toggle);
      try {
        await Api.put(`${cfg.path}/${toggle}`, { status: row.status === "dipinjam" ? "dikembalikan" : "dipinjam", catatan: row.catatan || "" });
        toast("Status diperbarui"); load();
      } catch (err) { toast(err.message || "Gagal", false); }
    }
    if (del && confirm("Hapus data ini?")) {
      try { await Api.del(`${cfg.path}/${del}`); toast("Data berhasil dihapus"); load(); }
      catch (err) { toast(err.message || "Gagal", false); }
    }
  });

  form.onsubmit = async (e) => {
    e.preventDefault();
    document.querySelectorAll(".err").forEach((x) => (x.textContent = ""));
    const body = {};
    cfg.fields.forEach((f) => {
      const v = form.elements[f.name].value;
      body[f.name] = f.type === "number" || f.type === "select" ? (v === "" ? 0 : Number(v)) : v;
    });
    const btn = document.getElementById("btn");
    btn.disabled = true; btn.textContent = "Menyimpan...";
    try {
      if (state.editId) await Api.put(`${cfg.path}/${state.editId}`, body);
      else await Api.post(cfg.path, body);
      toast("Data berhasil disimpan"); reset(); load();
    } catch (err) { toast(err.message || "Gagal", false); setErr(err.errors); }
    finally { btn.disabled = false; btn.textContent = state.editId ? "Simpan perubahan" : "Simpan data"; }
  };
  load();
}
