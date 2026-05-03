const FRONTEND_VERSION = "v1.1.0";

const $ = id => document.getElementById(id);

async function fetchVersion() {
  try {
    const res = await fetch("/api/version");
    if (!res.ok) return;
    const data = await res.json();
    $("backend-version").textContent = data.version || "unknown";
    $("replica-id").textContent = data.replica_id || "unknown";
  } catch (_) {}
}

async function fetchMessages() {
  try {
    const res = await fetch("/api/messages");
    if (!res.ok) return;
    const messages = await res.json();
    renderMessages(messages);
  } catch (_) {}
}

function renderMessages(messages) {
  const list = $("messages-list");
  if (!messages || messages.length === 0) {
    list.innerHTML = '<div class="empty-state">Сообщений пока нет. Будьте первым!</div>';
    return;
  }
  list.innerHTML = messages.map(m => `
    <div class="message-item">
      <div class="message-author">${escapeHtml(m.author)}</div>
      <div class="message-text">${escapeHtml(m.message)}</div>
      <div class="message-time">${formatDate(m.created_at)}</div>
    </div>
  `).join("");
}

function escapeHtml(str) {
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function formatDate(iso) {
  if (!iso) return "";
  const d = new Date(iso);
  return d.toLocaleString("ru-RU", { dateStyle: "short", timeStyle: "short" });
}

async function handleSubmit(e) {
  e.preventDefault();
  const author = $("input-author").value.trim();
  const message = $("input-message").value.trim();
  const errorEl = $("error-msg");
  const btn = $("submit-btn");

  errorEl.textContent = "";
  if (!author || !message) {
    errorEl.textContent = "Заполните имя и сообщение.";
    return;
  }

  btn.disabled = true;
  try {
    const res = await fetch("/api/messages", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ author, message }),
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      errorEl.textContent = body.error || "Ошибка сервера.";
      return;
    }
    $("input-author").value = "";
    $("input-message").value = "";
    await Promise.all([fetchVersion(), fetchMessages()]);
  } catch (err) {
    errorEl.textContent = "Сетевая ошибка: " + err.message;
  } finally {
    btn.disabled = false;
  }
}

function init() {
  $("frontend-version").textContent = FRONTEND_VERSION;
  $("messages-list").innerHTML = '<div class="loading">Загрузка…</div>';

  fetchVersion();
  fetchMessages();

  $("guestbook-form").addEventListener("submit", handleSubmit);
}

document.addEventListener("DOMContentLoaded", init);
