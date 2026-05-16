const $ = (sel) => document.querySelector(sel);

let chart;

function buildQuery(form) {
  const fd = new FormData(form);
  const p = new URLSearchParams();
  for (const [k, v] of fd.entries()) {
    if (v !== "" && v != null) p.set(k, v);
  }
  return p;
}

async function loadItems() {
  const p = buildQuery($("#filters"));
  const r = await fetch("/items/?" + p.toString());
  const items = await r.json();
  const tbody = $("#items tbody");
  tbody.innerHTML = "";
  for (const it of items) {
    const tr = document.createElement("tr");
    tr.className = it.type;
    tr.innerHTML = `
      <td>${it.id}</td><td>${it.type}</td><td>${it.amount}</td>
      <td>${it.category}</td><td>${it.date.slice(0,10)}</td>
      <td>${it.description || ""}</td>
      <td><button class="del" data-id="${it.id}">×</button></td>`;
    tbody.appendChild(tr);
  }
  $("#export").href = "/items/export.csv?" + p.toString();
}

async function loadAnalytics() {
  const p = buildQuery($("#filters"));
  p.delete("limit"); p.delete("offset");
  const r = await fetch("/analytics?" + p.toString());
  const a = await r.json();
  $("#analytics").innerHTML = `
    <div><b>count:</b> ${a.count}</div>
    <div><b>sum:</b> ${a.sum.toFixed(2)}</div>
    <div><b>avg:</b> ${a.avg.toFixed(2)}</div>
    <div><b>median:</b> ${a.median.toFixed(2)}</div>
    <div><b>p90:</b> ${a.p90.toFixed(2)}</div>`;

  const ctx = $("#chart").getContext("2d");
  const data = {
    labels: ["sum", "avg", "median", "p90"],
    datasets: [{ label: "amount", data: [a.sum, a.avg, a.median, a.p90], backgroundColor: ["#3a7bd5","#5cb85c","#f0ad4e","#d9534f"] }],
  };
  if (chart) { chart.data = data; chart.update(); }
  else chart = new Chart(ctx, { type: "bar", data, options: { responsive: true } });
}

async function refresh() { await Promise.all([loadItems(), loadAnalytics()]); }

$("#create-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const payload = {
    type: fd.get("type"),
    amount: Number(fd.get("amount")),
    category: fd.get("category"),
    date: new Date(fd.get("date")).toISOString(),
    description: fd.get("description") || "",
  };
  const r = await fetch("/items/", { method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(payload) });
  if (!r.ok) { alert("Ошибка: " + (await r.text())); return; }
  e.target.reset();
  await refresh();
});

$("#filters").addEventListener("submit", (e) => { e.preventDefault(); refresh(); });

$("#items").addEventListener("click", async (e) => {
  if (!e.target.classList.contains("del")) return;
  const id = e.target.dataset.id;
  if (!confirm("Удалить запись " + id + "?")) return;
  const r = await fetch("/items/" + id, { method: "DELETE" });
  if (!r.ok && r.status !== 204) { alert("Ошибка удаления"); return; }
  await refresh();
});

document.querySelector('input[name="date"]').valueAsDate = new Date();
refresh();
