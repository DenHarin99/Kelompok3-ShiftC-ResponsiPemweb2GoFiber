const Api = {
  token: () => localStorage.getItem("token"),
  async req(method, path, body) {
    const res = await fetch(window.API_URL + path, {
      method,
      headers: {
        "Content-Type": "application/json",
        ...(Api.token() ? { Authorization: "Bearer " + Api.token() } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    });
    const json = await res.json().catch(() => ({ success: false, message: "Respons tidak valid" }));
    if (res.status === 401 && Api.token()) {
      Auth.clear();
      location.hash = "#/login";
    }
    if (!res.ok) {
      const validationMessage = json.errors
        ? Object.values(json.errors)[0]
        : null;

      throw {
        status: res.status,
        message: validationMessage || json.message,
        errors: json.errors
      };
    }
    return json;
  },
  get: (p) => Api.req("GET", p),
  post: (p, b) => Api.req("POST", p, b),
  put: (p, b) => Api.req("PUT", p, b),
  del: (p) => Api.req("DELETE", p),
};

function toast(msg, ok = true) {
  const t = document.getElementById("toast");
  t.textContent = msg;
  t.className = ok ? "ok" : "bad";
  t.style.display = "block";
  setTimeout(() => (t.style.display = "none"), 3000);
}
