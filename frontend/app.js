const API_URL = window.API_URL || "http://localhost:8080";

const state = {
  items: [],
  analytics: null,
};

const $ = (id) => document.getElementById(id);
const money = new Intl.NumberFormat("ru-RU", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

document.addEventListener("DOMContentLoaded", () => {
  $("occurredAt").value = today();
  $("itemForm").addEventListener("submit", saveItem);
  $("cancelEdit").addEventListener("click", resetForm);
  $("refreshItems").addEventListener("click", loadItems);
  $("refreshAnalytics").addEventListener("click", loadAnalytics);

  ["filterFrom", "filterTo", "filterType", "filterCategory", "sort", "order"].forEach((id) => {
    $(id).addEventListener("change", () => {
      updateCsvLink();
      loadItems();
    });
  });

  ["analyticsFrom", "analyticsTo", "groupBy"].forEach((id) => {
    $(id).addEventListener("change", loadAnalytics);
  });

  updateCsvLink();
  loadItems();
  loadAnalytics();
});

async function saveItem(event) {
  event.preventDefault();
  setMessage("formMessage", "");

  const id = $("itemId").value;
  const payload = {
    type: $("type").value,
    amount: Number($("amount").value),
    category: $("category").value.trim(),
    occurred_at: $("occurredAt").value,
    note: $("note").value.trim(),
  };

  try {
    await request(id ? `/items/${id}` : "/items", {
      method: id ? "PUT" : "POST",
      body: JSON.stringify(payload),
    });
    resetForm();
    await Promise.all([loadItems(), loadAnalytics()]);
    setMessage("formMessage", "Сохранено");
  } catch (error) {
    setMessage("formMessage", error.message, true);
  }
}

async function loadItems() {
  setMessage("tableMessage", "Загрузка...");
  try {
    const items = await request(`/items?${listParams().toString()}`);
    state.items = items;
    renderItems();
    setMessage("tableMessage", items.length ? "" : "Записей пока нет");
  } catch (error) {
    setMessage("tableMessage", error.message, true);
  }
}

async function loadAnalytics() {
  try {
    const params = new URLSearchParams();
    addDateParam(params, "from", $("analyticsFrom").value);
    addDateParam(params, "to", $("analyticsTo").value);
    if ($("groupBy").value) params.set("group_by", $("groupBy").value);
    state.analytics = await request(`/analytics?${params.toString()}`);
    renderAnalytics();
  } catch (error) {
    $("metrics").innerHTML = `<p class="message">${escapeHtml(error.message)}</p>`;
    drawChart([]);
  }
}

function renderItems() {
  $("itemsBody").innerHTML = state.items.map((item) => `
    <tr>
      <td>${formatDate(item.occurred_at)}</td>
      <td><span class="badge ${item.type}">${item.type === "income" ? "Доход" : "Расход"}</span></td>
      <td>${escapeHtml(item.category)}</td>
      <td>${money.format(item.amount)}</td>
      <td>${escapeHtml(item.note || "")}</td>
      <td>
        <div class="row-actions">
          <button class="text-button" type="button" onclick="editItem('${item.id}')">Изменить</button>
          <button class="text-button danger" type="button" onclick="deleteItem('${item.id}')">Удалить</button>
        </div>
      </td>
    </tr>
  `).join("");
}

function renderAnalytics() {
  const a = state.analytics || {};
  $("metrics").innerHTML = [
    metric("Кол-во", a.count || 0),
    metric("Сумма", money.format(a.sum || 0)),
    metric("Доходы", money.format(a.income_sum || 0)),
    metric("Расходы", money.format(a.expense_sum || 0)),
    metric("Среднее", money.format(a.avg || 0)),
    metric("Медиана / P90", `${money.format(a.median || 0)} / ${money.format(a.p90 || 0)}`),
  ].join("");

  drawChart(a.groups || []);
}

function metric(label, value) {
  return `<div class="metric"><span>${label}</span><strong>${value}</strong></div>`;
}

window.editItem = (id) => {
  const item = state.items.find((candidate) => candidate.id === id);
  if (!item) return;

  $("itemId").value = item.id;
  $("type").value = item.type;
  $("amount").value = item.amount;
  $("category").value = item.category;
  $("occurredAt").value = item.occurred_at.slice(0, 10);
  $("note").value = item.note || "";
  $("formTitle").textContent = "Редактирование";
  $("cancelEdit").classList.remove("hidden");
  window.scrollTo({ top: 0, behavior: "smooth" });
};

window.deleteItem = async (id) => {
  if (!confirm("Удалить запись?")) return;
  try {
    await request(`/items/${id}`, { method: "DELETE" });
    await Promise.all([loadItems(), loadAnalytics()]);
  } catch (error) {
    setMessage("tableMessage", error.message, true);
  }
};

function resetForm() {
  $("itemForm").reset();
  $("itemId").value = "";
  $("occurredAt").value = today();
  $("formTitle").textContent = "Новая запись";
  $("cancelEdit").classList.add("hidden");
}

function listParams() {
  const params = new URLSearchParams();
  addDateParam(params, "from", $("filterFrom").value);
  addDateParam(params, "to", $("filterTo").value);
  ["type", "category", "sort", "order"].forEach((key) => {
    const el = key === "type" ? $("filterType") : key === "category" ? $("filterCategory") : $(key);
    if (el.value.trim()) params.set(key, el.value.trim());
  });
  params.set("limit", "100");
  return params;
}

function updateCsvLink() {
  $("csvLink").href = `${API_URL}/items.csv?${listParams().toString()}`;
}

async function request(path, options = {}) {
  const response = await fetch(`${API_URL}${path}`, {
    headers: { "Content-Type": "application/json", ...(options.headers || {}) },
    ...options,
  });

  if (response.status === 204) return null;
  const isJson = response.headers.get("content-type")?.includes("application/json");
  const payload = isJson ? await response.json() : await response.text();
  if (!response.ok) {
    throw new Error(payload?.error || "Request failed");
  }
  return payload;
}

function addDateParam(params, key, value) {
  if (value) params.set(key, value);
}

function setMessage(id, value, isError = false) {
  const el = $(id);
  el.textContent = value;
  el.style.color = isError ? "var(--danger)" : "var(--muted)";
}

function today() {
  return new Date().toISOString().slice(0, 10);
}

function formatDate(value) {
  return new Date(value).toLocaleDateString("ru-RU");
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

function drawChart(groups) {
  const canvas = $("analyticsChart");
  const ctx = canvas.getContext("2d");
  const ratio = window.devicePixelRatio || 1;
  const width = canvas.clientWidth;
  const height = 180;
  canvas.width = width * ratio;
  canvas.height = height * ratio;
  ctx.scale(ratio, ratio);
  ctx.clearRect(0, 0, width, height);

  ctx.fillStyle = "#ffffff";
  ctx.fillRect(0, 0, width, height);

  if (!groups.length) {
    ctx.fillStyle = "#68737d";
    ctx.font = "14px system-ui";
    ctx.fillText("Выберите группировку, чтобы увидеть график", 18, 96);
    return;
  }

  const max = Math.max(...groups.map((group) => Math.abs(group.net_sum || group.sum || 0)), 1);
  const gap = 8;
  const pad = 30;
  const barWidth = Math.max(16, (width - pad * 2 - gap * (groups.length - 1)) / groups.length);
  const zeroY = height - 42;

  ctx.strokeStyle = "#dce3e8";
  ctx.beginPath();
  ctx.moveTo(pad, zeroY);
  ctx.lineTo(width - pad, zeroY);
  ctx.stroke();

  groups.forEach((group, index) => {
    const value = group.net_sum || group.sum || 0;
    const barHeight = Math.max(2, Math.abs(value) / max * 100);
    const x = pad + index * (barWidth + gap);
    const y = value >= 0 ? zeroY - barHeight : zeroY;
    ctx.fillStyle = value >= 0 ? "#0f766e" : "#c2410c";
    ctx.fillRect(x, y, barWidth, barHeight);

    ctx.fillStyle = "#68737d";
    ctx.font = "11px system-ui";
    const label = String(group.key).slice(0, 10);
    ctx.fillText(label, x, height - 18);
  });
}
