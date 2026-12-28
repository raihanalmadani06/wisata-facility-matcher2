// Interaksi halaman Wisata Facility Matcher.
// Semua perhitungan dilakukan di backend Go; file ini hanya mengirim request
// dan menampilkan hasilnya.
"use strict";

const COLORS = { iterative: "#8B7BFF", recursive: "#34D399", comparisons: "#C4C0D8" };
const nf = new Intl.NumberFormat("id-ID");
const nf2 = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });
const nf3 = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 3 });

const $ = (sel) => document.querySelector(sel);

// ---------- Utilitas ----------

function el(tag, attrs = {}, children = []) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") node.className = v;
    else if (k === "text") node.textContent = v;
    else node.setAttribute(k, v);
  }
  for (const c of [].concat(children)) {
    if (c == null) continue;
    node.append(c instanceof Node ? c : document.createTextNode(String(c)));
  }
  return node;
}

async function postJSON(url, body) {
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  let data;
  try {
    data = await res.json();
  } catch {
    throw new Error(`Server membalas dengan status ${res.status}.`);
  }
  if (!res.ok) throw new Error(data.error || `Terjadi kesalahan (${res.status}).`);
  return data;
}

function showError(box, err) {
  box.textContent = err ? err.message || String(err) : "";
  box.hidden = !err;
}

function radioValue(name) {
  const r = document.querySelector(`input[name="${name}"]:checked`);
  return r ? r.value : "both";
}

// Waktu dalam nanodetik ke teks yang mudah dibaca.
function formatTime(ns) {
  if (ns == null) return "–";
  if (ns < 1e3) return `${nf2.format(ns)} ns`;
  if (ns < 1e6) return `${nf2.format(ns / 1e3)} µs`;
  if (ns < 1e9) return `${nf2.format(ns / 1e6)} ms`;
  return `${nf2.format(ns / 1e9)} s`;
}

function summaryItem(label, value, cls = "") {
  return el("div", { class: `item ${cls}` }, [
    el("span", { class: "label", text: label }),
    el("span", { class: "value", text: value }),
  ]);
}

function renderSegments(target, segments) {
  for (const s of segments) {
    target.append(s.hit ? el("mark", { text: s.text }) : document.createTextNode(s.text));
  }
}

// ---------- Tab ----------

// Tombol tab ada di dua tempat (navigasi atas dan sidebar), keduanya ikut ditandai.
// Tab yang aktif juga dicatat di alamat (#cari, #manual, #analisis) agar bertahan saat halaman dimuat ulang.
function openTab(name, { scroll = true } = {}) {
  const panel = document.getElementById(`tab-${name}`);
  if (!panel) return;
  document.querySelectorAll(".tab").forEach((t) => {
    const active = t.dataset.tab === name;
    t.classList.toggle("active", active);
    if (active) t.setAttribute("aria-current", "page");
    else t.removeAttribute("aria-current");
  });
  document.querySelectorAll(".tab-panel").forEach((p) => p.classList.toggle("active", p === panel));

  const path = panel.dataset.path;
  $("#pane-title").textContent = panel.dataset.title;
  $("#window-url").textContent = `${location.host || "localhost:8080"}/${path ? `#${path}` : ""}`;
  history.replaceState(null, "", path ? `#${path}` : location.pathname);

  if (scroll) {
    const top = $("#app").getBoundingClientRect().top;
    if (top < 0 || top > window.innerHeight * 0.5) $("#app").scrollIntoView({ block: "start" });
  }
}

function tabFromHash() {
  const path = location.hash.slice(1);
  const panel = path && document.querySelector(`.tab-panel[data-path="${CSS.escape(path)}"]`);
  return panel ? panel.id.replace("tab-", "") : null;
}

document.querySelectorAll(".tab").forEach((t) => t.addEventListener("click", () => openTab(t.dataset.tab)));
document.querySelectorAll("[data-goto]").forEach((b) =>
  b.addEventListener("click", (e) => {
    e.preventDefault();
    openTab(b.dataset.goto);
  })
);
document.querySelectorAll("[data-format-number]").forEach((n) => (n.textContent = nf.format(Number(n.dataset.formatNumber))));
$("#today").textContent = new Intl.DateTimeFormat("id-ID", { weekday: "long", day: "numeric", month: "short" }).format(new Date());

const initialTab = tabFromHash();
if (initialTab) openTab(initialTab, { scroll: false });

// ---------- Filter dataset ----------

async function loadFilters() {
  try {
    const res = await fetch("/api/dataset/filters");
    const data = await res.json();
    const city = $("#search-city");
    const cat = $("#search-category");
    data.cities.forEach((c) => city.append(el("option", { value: c, text: c })));
    data.categories.forEach((c) => cat.append(el("option", { value: c, text: c })));
  } catch (err) {
    showError($("#search-error"), new Error("Daftar kota dan kategori gagal dimuat."));
  }
}

// ---------- Cari fasilitas di dataset ----------

document.querySelectorAll("[data-keyword]").forEach((chip) =>
  chip.addEventListener("click", () => {
    $("#search-keyword").value = chip.dataset.keyword;
    $("#search-form").requestSubmit();
  })
);

$("#search-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const errBox = $("#search-error");
  const btn = e.submitter || $("#search-form button[type=submit]");
  showError(errBox, null);
  btn.disabled = true;
  try {
    const data = await postJSON("/api/search/dataset", {
      keyword: $("#search-keyword").value,
      city: $("#search-city").value,
      category: $("#search-category").value,
      method: radioValue("search-method"),
      whole_word: $("#search-whole").checked,
    });
    renderSearch(data);
  } catch (err) {
    showError(errBox, err);
  } finally {
    btn.disabled = false;
  }
});

function renderSearch(data) {
  const sum = $("#search-summary");
  sum.replaceChildren(
    summaryItem("Destinasi diperiksa", nf.format(data.searched_places)),
    summaryItem("Destinasi menyebut kata", nf.format(data.matched_places)),
    summaryItem("Total kemunculan", nf.format(data.total_occurrences)),
    summaryItem("Panjang pola m", nf.format(data.m))
  );
  if (data.iterative) {
    sum.append(summaryItem("Waktu iteratif (total)", formatTime(data.iterative.time_ns), "iter"));
  }
  if (data.recursive) {
    sum.append(summaryItem("Waktu rekursif (total)", formatTime(data.recursive.time_ns), "rec"));
  }
  const comps = (data.iterative || data.recursive).comparisons;
  sum.append(summaryItem("Perbandingan karakter", nf.format(comps)));
  if (data.results_match !== undefined) {
    sum.append(summaryItem("Hasil kedua metode", data.results_match ? "Sama" : "Berbeda", data.results_match ? "ok" : "bad"));
  }
  sum.hidden = false;

  const list = $("#search-results");
  list.replaceChildren();
  if (data.places.length === 0) {
    list.append(el("div", { class: "card empty" }, [
      `Kata "${data.keyword}" tidak ditemukan pada deskripsi destinasi yang dipilih.`,
    ]));
    return;
  }
  for (const p of data.places) {
    const card = el("article", { class: "card place" });
    card.append(
      el("div", { class: "place-head" }, [
        el("h3", { text: p.name }),
        el("div", { class: "badges" }, [
          el("span", { class: "badge", text: p.city }),
          el("span", { class: "badge", text: p.category }),
          el("span", { class: "badge n", text: `n = ${nf.format(p.n)}` }),
          el("span", { class: "badge count", text: `${p.count}× ditemukan` }),
        ]),
      ])
    );
    for (const s of p.snippets) {
      const para = el("p", { class: "snippet" });
      if (s.prefix) para.append("… ");
      renderSegments(para, s.segments);
      if (s.suffix) para.append(" …");
      card.append(para);
    }
    card.append(el("div", { class: "positions", text: `Posisi (indeks karakter): ${p.positions.join(", ")}` }));
    list.append(card);
  }
}

// ---------- Mode manual ----------

$("#manual-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const errBox = $("#manual-error");
  const btn = e.submitter || $("#manual-form button[type=submit]");
  showError(errBox, null);
  btn.disabled = true;
  try {
    const data = await postJSON("/api/search", {
      text: $("#manual-text").value,
      pattern: $("#manual-pattern").value,
      method: radioValue("manual-method"),
      whole_word: $("#manual-whole").checked,
    });
    renderManual(data);
  } catch (err) {
    showError(errBox, err);
  } finally {
    btn.disabled = false;
  }
});

function renderManual(data) {
  $("#manual-output").hidden = false;
  const sum = $("#manual-summary");
  sum.replaceChildren(
    summaryItem("Panjang teks n", nf.format(data.n)),
    summaryItem("Panjang pola m", nf.format(data.m)),
    summaryItem("Kemunculan", nf.format(data.count))
  );
  const first = data.iterative || data.recursive;
  sum.append(summaryItem("Perbandingan karakter", nf.format(first.comparisons)));
  if (data.iterative) sum.append(summaryItem("Waktu iteratif", formatTime(data.iterative.time_ns), "iter"));
  if (data.recursive) sum.append(summaryItem("Waktu rekursif", formatTime(data.recursive.time_ns), "rec"));
  if (data.results_match !== undefined) {
    sum.append(summaryItem("Hasil kedua metode", data.results_match ? "Sama" : "Berbeda", data.results_match ? "ok" : "bad"));
  }
  if (first.positions && first.positions.length) {
    sum.append(summaryItem("Posisi", first.positions.slice(0, 12).join(", ") + (first.positions.length > 12 ? ", …" : ""), "wide"));
  }

  const box = $("#manual-highlight");
  box.replaceChildren();
  renderSegments(box, data.segments);

  const traceCard = $("#trace-card");
  if (data.trace && data.trace.steps.length) {
    renderTrace(data.trace);
    traceCard.hidden = false;
  } else {
    traceCard.hidden = true;
  }
}

function renderTrace(trace) {
  const wrap = $("#trace");
  wrap.replaceChildren();
  const textRow = el("div", { class: "trace-row trace-text" }, [el("span", { class: "trace-label", text: "Teks T" })]);
  trace.text.forEach((ch) => textRow.append(el("span", { class: "trace-cell", text: ch === " " ? "·" : ch })));
  wrap.append(textRow);

  for (const s of trace.steps) {
    const row = el("div", { class: `trace-row${s.matched ? " found" : ""}` }, [
      el("span", { class: "trace-label", text: `i = ${s.shift}` }),
    ]);
    for (let k = 0; k < s.shift; k++) row.append(el("span", { class: "trace-cell" }));
    trace.pattern.forEach((ch, j) => {
      let cls = "skip";
      if (j < s.compared) cls = s.matched || j < s.compared - 1 ? "ok" : "bad";
      row.append(el("span", { class: `trace-cell ${cls}`, text: ch === " " ? "·" : ch }));
    });
    row.append(el("span", {
      class: "trace-note",
      text: `${s.compared} perbandingan${s.matched ? " · DITEMUKAN" : ""}`,
    }));
    wrap.append(row);
  }
}

// ---------- Benchmark ----------

let chart = null;
let lastReport = null;

const scenarioHints = {
  "worst-fixed": "Teks \"aaa…a\" dan pola \"aa…ab\": setiap posisi dibandingkan penuh sebanyak m karakter. Karena m tetap, waktu tumbuh linear terhadap n.",
  "worst-half": "Pola sepanjang m = ⌊n/2⌋. Jumlah perbandingan ≈ n²/4, sehingga grafik terlihat kuadratik dan faktor m pada O(n·m) tampak jelas.",
  best: "Huruf pertama pola tidak pernah cocok, sehingga setiap posisi hanya butuh 1 perbandingan: n − m + 1 perbandingan.",
  real: "Teks diambil dari gabungan deskripsi dataset sepanjang n karakter, lalu dicari kata yang dipilih.",
};

function updateScenarioFields() {
  const sc = $("#bench-scenario").value;
  $("#bench-m-field").hidden = !(sc === "best" || sc === "worst-fixed");
  $("#bench-pattern-field").hidden = sc !== "real";
  $("#bench-hint").textContent = scenarioHints[sc];
}
$("#bench-scenario").addEventListener("change", updateScenarioFields);
updateScenarioFields();

document.querySelectorAll("[data-sizes]").forEach((chip) =>
  chip.addEventListener("click", () => ($("#bench-sizes").value = chip.dataset.sizes))
);

function parseSizes(text) {
  const parts = text.split(/[,;\s]+/).filter(Boolean);
  const sizes = parts.map((p) => Number(p.replace(/\./g, "")));
  if (!sizes.length) throw new Error("Isi minimal satu ukuran input n.");
  const bad = parts.find((p, i) => !Number.isInteger(sizes[i]) || sizes[i] < 1);
  if (bad !== undefined) throw new Error(`"${bad}" bukan ukuran input yang valid.`);
  return sizes;
}

$("#bench-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const errBox = $("#bench-error");
  const btn = $("#bench-run");
  showError(errBox, null);
  let sizes;
  try {
    sizes = parseSizes($("#bench-sizes").value);
  } catch (err) {
    showError(errBox, err);
    return;
  }
  btn.disabled = true;
  $("#bench-loading").hidden = false;
  try {
    const data = await postJSON("/api/benchmark", {
      sizes,
      scenario: $("#bench-scenario").value,
      pattern_len: Number($("#bench-m").value),
      pattern: $("#bench-pattern").value,
      repetitions: Number($("#bench-reps").value),
      method: radioValue("bench-method"),
    });
    lastReport = data;
    renderBenchmark(data);
  } catch (err) {
    showError(errBox, err);
  } finally {
    btn.disabled = false;
    $("#bench-loading").hidden = true;
  }
});

function ratio(m) {
  return m.iterative_ns && m.recursive_ns ? m.recursive_ns / m.iterative_ns : null;
}

// Jumlah perbandingan menurut rumus pada skenario sintetis (teks "aaa…a"):
//   terbaik  : huruf pertama pola selalu berbeda → 1 perbandingan per posisi → n − m + 1
//   terburuk : m − 1 huruf cocok lalu huruf terakhir berbeda → m per posisi → (n − m + 1)·m
// Skenario data nyata tidak punya rumus tunggal, hanya batas bawah dan atas.
function theoreticalComparisons(scenario, n, m) {
  if (m > n) return 0;
  const shifts = n - m + 1;
  if (scenario === "best") return shifts;
  if (scenario === "worst-fixed" || scenario === "worst-half") return shifts * m;
  return null;
}

function renderBenchmark(data) {
  $("#bench-output").hidden = false;
  if (data.truncated) showError($("#bench-error"), new Error(data.note));

  const tbody = $("#bench-table tbody");
  tbody.replaceChildren();
  let hasShortText = false;
  for (const m of data.measurements) {
    const r = ratio(m);
    const same = m.results_match == null ? "–" : m.results_match ? "Ya" : "Tidak";
    const theory = theoreticalComparisons(data.scenario, m.n, m.m);
    const short = m.m > m.n;
    hasShortText ||= short;
    tbody.append(
      el("tr", short ? { class: "row-short", title: "n < m: pola lebih panjang daripada teks" } : {}, [
        el("td", { class: "num", text: `${nf.format(m.n)}${short ? "*" : ""}` }),
        el("td", { class: "num", text: nf.format(m.m) }),
        el("td", { class: "num", text: nf.format(m.comparisons) }),
        el("td", {
          class: `num ${theory == null ? "" : theory === m.comparisons ? "tag-ok" : "tag-bad"}`,
          text: theory == null ? "–" : nf.format(theory),
        }),
        el("td", { class: "num", text: m.iterative_ns == null ? "–" : nf3.format(m.iterative_ns / 1e3) }),
        el("td", { class: "num", text: m.recursive_ns == null ? "–" : nf3.format(m.recursive_ns / 1e3) }),
        el("td", { class: "num", text: r == null ? "–" : `${nf2.format(r)}×` }),
        el("td", { class: m.results_match === false ? "tag-bad" : m.results_match ? "tag-ok" : "", text: same }),
      ])
    );
  }
  $("#bench-footnote").hidden = !hasShortText;
  renderAnalysis(data);

  const env = data.environment;
  $("#bench-env").textContent =
    `Kondisi: ${env.go_version}, ${env.os}/${env.arch}, ${env.cpus} CPU · median dari ${data.repetitions} pengulangan` +
    `${data.pattern ? ` · pola "${data.pattern}"` : ""} · total ${nf2.format(data.elapsed_ms / 1000)} detik. ` +
    "Waktu adalah rata-rata per panggilan fungsi; untuk n kecil fungsi dipanggil berulang kali dalam satu sampel.";

  drawChart();
}

// ---------- Analisis otomatis hasil benchmark ----------

// Kemiringan garis regresi log(waktu) terhadap log(n). Jika waktu ∝ n^k,
// kemiringannya ≈ k: 1 berarti linear, 2 berarti kuadratik.
function growthExponent(points) {
  const pts = points.filter((p) => p.x > 0 && p.y > 0).map((p) => ({ x: Math.log(p.x), y: Math.log(p.y) }));
  if (pts.length < 2) return null;
  const mx = pts.reduce((s, p) => s + p.x, 0) / pts.length;
  const my = pts.reduce((s, p) => s + p.y, 0) / pts.length;
  let num = 0;
  let den = 0;
  for (const p of pts) {
    num += (p.x - mx) * (p.y - my);
    den += (p.x - mx) ** 2;
  }
  return den === 0 ? null : num / den;
}

function median(xs) {
  if (!xs.length) return null;
  const s = [...xs].sort((a, b) => a - b);
  const k = s.length >> 1;
  return s.length % 2 ? s[k] : (s[k - 1] + s[k]) / 2;
}

function analysisItem(label, value, sub, cls = "") {
  return el("div", { class: `item ${cls}` }, [
    el("span", { class: "label", text: label }),
    el("span", { class: "value", text: value }),
    el("span", { class: "sub", text: sub }),
  ]);
}

function renderAnalysis(data) {
  const ms = data.measurements.filter((m) => m.m <= m.n);
  const sc = data.scenario;
  const expected = sc === "worst-half" ? 2 : 1;
  const expectedText = expected === 2 ? "n² (kuadratik)" : "n (linear)";
  const items = [];
  const sentences = [];

  // 1. Jumlah perbandingan dibandingkan dengan rumus teoretis.
  if (sc === "real") {
    const inside = ms.filter((m) => m.comparisons >= m.n - m.m + 1 && m.comparisons <= (m.n - m.m + 1) * m.m).length;
    items.push(analysisItem("Perbandingan dalam batas teori", `${inside} / ${ms.length}`,
      "ukuran di antara batas terbaik dan terburuk", inside === ms.length ? "ok" : "bad"));
    const perShift = median(ms.map((m) => m.comparisons / (m.n - m.m + 1)));
    if (perShift != null) {
      sentences.push(`Pada data nyata, rata-rata hanya ${nf2.format(perShift)} perbandingan per posisi karena huruf pertama pola jarang langsung cocok, sehingga kinerjanya dekat ke kasus terbaik Θ(n − m + 1).`);
    }
  } else {
    const exact = ms.filter((m) => theoreticalComparisons(sc, m.n, m.m) === m.comparisons).length;
    const formula = sc === "best" ? "n − m + 1" : "(n − m + 1)·m";
    items.push(analysisItem("Perbandingan sesuai rumus", `${exact} / ${ms.length}`,
      `ukuran input tepat sama dengan ${formula}`, exact === ms.length ? "ok" : "bad"));
    sentences.push(exact === ms.length
      ? `Jumlah perbandingan karakter tepat sama dengan rumus ${formula} di semua ukuran input, jadi analisis kompleksitas teoretis terbukti pada data.`
      : `Jumlah perbandingan karakter tidak selalu sama dengan rumus ${formula}; periksa kembali implementasinya.`);
  }

  // 2. Laju pertumbuhan waktu. Ukuran kecil diabaikan karena waktunya didominasi
  //    biaya tetap (pemanggilan fungsi, timer), bukan biaya pencocokan.
  const minN = ms.filter((m) => m.n >= 1000).length >= 3 ? 1000 : 100;
  const big = ms.filter((m) => m.n >= minN);
  const fitSet = big.length >= 3 ? big : ms;
  const fitFrom = big.length >= 3 ? `n ≥ ${nf.format(minN)}` : "semua n";
  const growth = {};
  let allFit = true;
  for (const [key, label] of [["iterative_ns", "Iteratif"], ["recursive_ns", "Rekursif"]]) {
    const k = growthExponent(fitSet.filter((m) => m[key] != null).map((m) => ({ x: m.n, y: m[key] })));
    if (k == null) continue;
    growth[label] = k;
    const fits = Math.abs(k - expected) <= 0.3;
    allFit &&= fits;
    items.push(analysisItem(`Pertumbuhan ${label.toLowerCase()}`, `≈ n^${nf2.format(k)}`,
      `teori ${expectedText}, ${fits ? "sesuai" : "menyimpang"} (${fitFrom})`, `${label === "Iteratif" ? "iter" : "rec"} ${fits ? "" : "bad"}`));
  }
  const growthNames = Object.keys(growth);
  if (growthNames.length) {
    const parts = growthNames.map((g) => `${g.toLowerCase()} ≈ n^${nf2.format(growth[g])}`).join(" dan ");
    const why = sc === "worst-half"
      ? "Karena m = ⌊n/2⌋ ikut membesar, O(n·m) menjadi O(n²), sehingga waktunya tumbuh kuadratik."
      : sc === "best"
        ? "Pada kasus terbaik setiap posisi hanya butuh satu perbandingan, sehingga waktunya tumbuh linear Θ(n − m + 1)."
        : "Karena m tetap, O(n·m) tumbuh linear terhadap n.";
    const noise = allFit ? "" : " Selisih dari teori biasanya berasal dari noise pengukuran (cache CPU, aplikasi lain, resolusi timer); coba tambah jumlah pengulangan.";
    sentences.push(`Laju pertumbuhan waktu dihitung dari kemiringan grafik log-log untuk ${fitFrom}: ${parts} (teori: ${expectedText}). ${why}${noise}`);
  } else {
    sentences.push("Tambahkan lebih banyak ukuran input agar laju pertumbuhan waktu bisa dihitung.");
  }

  // 3. Selisih rekursif terhadap iteratif.
  const ratioSet = ms.filter((m) => m.n >= 100);
  const r = median((ratioSet.length ? ratioSet : ms).map(ratio).filter((x) => x != null));
  if (r != null) {
    const slower = r >= 1;
    items.push(analysisItem("Rekursif / iteratif", `${nf2.format(r)}×`,
      `${slower ? "lebih lambat" : "lebih cepat"}, median untuk ${ratioSet.length ? "n ≥ 100" : "semua n"}`, "rec"));
    sentences.push(slower
      ? `Kedua metode berada di kelas kompleksitas yang sama, tetapi versi rekursif rata-rata ${nf2.format(r)}× lebih lambat karena setiap langkahnya berupa pemanggilan fungsi dan membutuhkan call stack O(n), sedangkan versi iteratif hanya memakai memori O(1).`
      : `Kedua metode berada di kelas kompleksitas yang sama; pada pengukuran ini versi rekursif tidak lebih lambat (${nf2.format(r)}×), kemungkinan karena noise pengukuran.`);
  }

  // 4. Kebenaran hasil.
  const checked = data.measurements.filter((m) => m.results_match != null);
  if (checked.length) {
    const same = checked.filter((m) => m.results_match).length;
    items.push(analysisItem("Hasil kedua metode", same === checked.length ? "Identik" : "Berbeda",
      `${same} dari ${checked.length} ukuran`, same === checked.length ? "ok" : "bad"));
  }

  $("#bench-analysis").replaceChildren(...items);
  $("#bench-conclusion").textContent = sentences.join(" ");
}

const scenarioLabels = {
  "worst-fixed": "Kasus terburuk, m tetap",
  "worst-half": "Kasus terburuk, m = ⌊n/2⌋",
  best: "Kasus terbaik",
  real: "Data nyata",
};

// Garis vertikal putus-putus pada titik yang sedang ditunjuk kursor.
const crosshair = {
  id: "crosshair",
  afterDatasetsDraw(c) {
    const active = c.tooltip && c.tooltip.getActiveElements();
    if (!active || !active.length) return;
    const x = active[0].element.x;
    const { top, bottom } = c.chartArea;
    const ctx = c.ctx;
    ctx.save();
    ctx.setLineDash([3, 4]);
    ctx.strokeStyle = "rgba(139, 123, 255, 0.6)";
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(x, top);
    ctx.lineTo(x, bottom);
    ctx.stroke();
    ctx.restore();
  },
};

// Isi bergradasi di bawah garis.
function areaFill(color) {
  return ({ chart: c }) => {
    if (!c.chartArea) return "transparent";
    const g = c.ctx.createLinearGradient(0, c.chartArea.top, 0, c.chartArea.bottom);
    g.addColorStop(0, color + "33");
    g.addColorStop(1, color + "00");
    return g;
  };
}

function drawChart() {
  if (!lastReport) return;
  const metric = radioValue("chart-metric");
  const log = $("#chart-log").checked;
  const ms = lastReport.measurements;
  const datasets = [];

  const line = (label, color, points, { dashed = false, fill = false } = {}) => ({
    label, data: points, borderColor: color,
    backgroundColor: fill ? areaFill(color) : color,
    fill: fill ? "origin" : false,
    borderWidth: 2.2, borderDash: dashed ? [5, 5] : [],
    pointRadius: 0, pointHoverRadius: 5, pointHitRadius: 12,
    pointBackgroundColor: "#17142A", pointBorderColor: color, pointBorderWidth: 2,
    cubicInterpolationMode: "monotone",
    dashed,
  });

  if (metric === "time") {
    if (ms.some((m) => m.iterative_ns != null)) {
      datasets.push(line("Iteratif", COLORS.iterative, ms.filter((m) => m.iterative_ns != null).map((m) => ({ x: m.n, y: m.iterative_ns / 1e3 })), { fill: true }));
    }
    if (ms.some((m) => m.recursive_ns != null)) {
      datasets.push(line("Rekursif", COLORS.recursive, ms.filter((m) => m.recursive_ns != null).map((m) => ({ x: m.n, y: m.recursive_ns / 1e3 })), { dashed: true }));
    }
  } else if (metric === "ratio") {
    datasets.push(line("Rekursif / Iteratif", COLORS.iterative, ms.filter((m) => ratio(m) != null).map((m) => ({ x: m.n, y: ratio(m) })), { fill: true }));
  } else {
    datasets.push(line("Perbandingan karakter", COLORS.comparisons, ms.map((m) => ({ x: m.n, y: m.comparisons })), { fill: true }));
  }

  const yTitle = { time: "Waktu per panggilan (µs)", ratio: "Rasio (kali lipat)", comparisons: "Jumlah perbandingan" }[metric];
  const unit = { time: " µs", ratio: "×", comparisons: "" }[metric];

  // Legenda dibuat sendiri agar gaya garisnya (utuh / putus-putus) sama dengan grafik.
  $("#chart-legend").replaceChildren(
    ...datasets.map((d) => {
      const mark = el("i", { class: `line${d.dashed ? " rec" : ""}` });
      mark.style.borderTopColor = d.borderColor;
      return el("span", { class: "legend-item" }, [mark, d.label]);
    })
  );
  $("#chart-caption").textContent =
    `${scenarioLabels[lastReport.scenario] || lastReport.scenario} · ${yTitle}${log ? " · skala log" : ""}`;

  const mono = "'JetBrains Mono', 'Cascadia Mono', Consolas, monospace";
  const tickColor = "#8E8AA6";

  if (chart) chart.destroy();
  chart = new Chart($("#bench-chart"), {
    type: "line",
    data: { datasets },
    plugins: [crosshair],
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: { mode: "nearest", axis: "x", intersect: false },
      layout: { padding: { top: 6 } },
      scales: {
        x: {
          type: log ? "logarithmic" : "linear",
          title: { display: true, text: "Ukuran input n (karakter)", color: tickColor, font: { size: 11.5 } },
          ticks: { callback: (v) => nf.format(v), color: tickColor, font: { family: mono, size: 10.5 }, maxRotation: 0 },
          grid: { display: false },
          border: { color: "rgba(255,255,255,0.12)" },
        },
        y: {
          type: log ? "logarithmic" : "linear",
          beginAtZero: !log,
          title: { display: true, text: yTitle, color: tickColor, font: { size: 11.5 } },
          ticks: { callback: (v) => nf3.format(v), color: tickColor, font: { family: mono, size: 10.5 }, maxTicksLimit: 6 },
          grid: { color: "rgba(255,255,255,0.06)" },
          border: { display: false },
        },
      },
      plugins: {
        legend: { display: false },
        tooltip: {
          backgroundColor: "#0C0A17",
          borderColor: "rgba(255,255,255,0.14)",
          borderWidth: 1,
          padding: 12,
          cornerRadius: 10,
          boxPadding: 6,
          boxWidth: 8,
          boxHeight: 8,
          usePointStyle: true,
          titleColor: "#A19DB8",
          titleFont: { family: mono, size: 10.5, weight: "600" },
          bodyColor: "#F4F2FF",
          bodyFont: { family: mono, size: 12 },
          callbacks: {
            title: (items) => `N = ${nf.format(items[0].parsed.x)}`,
            label: (it) => ` ${it.dataset.label}   ${nf3.format(it.parsed.y)}${unit}`,
            labelColor: (it) => ({ borderColor: it.dataset.borderColor, backgroundColor: it.dataset.borderColor }),
          },
        },
      },
    },
  });
}

document.querySelectorAll('input[name="chart-metric"]').forEach((r) => r.addEventListener("change", drawChart));
$("#chart-log").addEventListener("change", drawChart);

$("#bench-download").addEventListener("click", () => {
  if (!lastReport) return;
  const rows = [["scenario", "pattern", "n", "m", "comparisons", "theoretical_comparisons", "iterative_ns", "recursive_ns", "ratio", "results_match"]];
  for (const m of lastReport.measurements) {
    const r = ratio(m);
    rows.push([
      lastReport.scenario, lastReport.pattern || "", m.n, m.m, m.comparisons,
      theoreticalComparisons(lastReport.scenario, m.n, m.m) ?? "",
      m.iterative_ns == null ? "" : m.iterative_ns.toFixed(1),
      m.recursive_ns == null ? "" : m.recursive_ns.toFixed(1),
      r == null ? "" : r.toFixed(3),
      m.results_match == null ? "" : m.results_match,
    ]);
  }
  const csv = rows.map((r) => r.map((v) => `"${String(v).replace(/"/g, '""')}"`).join(",")).join("\n");
  const url = URL.createObjectURL(new Blob([csv], { type: "text/csv" }));
  const a = el("a", { href: url, download: `benchmark-${lastReport.scenario}.csv` });
  document.body.append(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
});

loadFilters();

// ---------- Efek 3D ----------

const reduceMotion = matchMedia("(prefers-reduced-motion: reduce)").matches;

// Peragaan di hero: pola P digeser satu posisi demi satu posisi di atas teks T,
// persis seperti Naive String Matching (cocok = hijau, berbeda = merah, ditemukan = violet).
(function matcher3D() {
  const textBox = $("#m3d-text");
  const patBox = $("#m3d-pattern");
  const step = $("#m3d-step");
  if (!textBox) return;

  const T = "tersedia area parkir";
  const P = "parkir";
  const n = T.length;
  const m = P.length;

  const tile = (ch, cls = "") =>
    el("div", { class: `tile ${cls}` }, [
      el("span", { class: "face top", text: ch === " " ? "·" : ch }),
      el("span", { class: "face front" }),
      el("span", { class: "face side" }),
    ]);
  const tiles = [...T].map((ch) => tile(ch, ch === " " ? "space" : ""));
  textBox.append(...tiles);
  patBox.append(...[...P].map((ch) => tile(ch, "glass")));

  function show(i) {
    let k = 0;
    while (k < m && T[i + k] === P[k]) k++;
    const found = k === m;
    tiles.forEach((t, idx) => {
      const j = idx - i;
      t.classList.toggle("found", found && j >= 0 && j < m);
      t.classList.toggle("ok", !found && j >= 0 && j < k);
      t.classList.toggle("bad", !found && j === k);
    });
    patBox.style.setProperty("--i", i);
    patBox.classList.toggle("found", found);
    step.textContent = `i = ${i} · ${found ? m : k + 1} perbandingan${found ? " · DITEMUKAN" : ""}`;
    return found;
  }

  if (reduceMotion) {
    show(T.indexOf(P));
    return;
  }

  let i = 0;
  let timer = 0;
  let visible = true;
  function tick() {
    const found = show(i);
    const next = i + 1 > n - m ? 0 : i + 1;
    patBox.classList.toggle("jump", next === 0); // kembali ke awal dengan gerakan lebih panjang
    i = next;
    timer = setTimeout(() => visible && tick(), found ? 2200 : 650);
  }
  // Animasi berhenti saat hero tidak terlihat, agar tidak membebani browser.
  new IntersectionObserver(([entry]) => {
    const wasVisible = visible;
    visible = entry.isIntersecting;
    if (visible && !wasVisible) {
      clearTimeout(timer);
      tick();
    }
  }).observe(textBox);
  tick();
})();

// Jendela aplikasi miring dalam perspektif, lalu rata saat di-scroll.
(function windowTilt() {
  const wrap = $("#app");
  const inner = wrap && wrap.querySelector(".window-3d");
  if (!inner || reduceMotion) return;
  let raf = 0;
  function update() {
    raf = 0;
    const top = wrap.getBoundingClientRect().top;
    const vh = window.innerHeight;
    const tilt = Math.min(1, Math.max(0, (top - vh * 0.1) / (vh * 0.75)));
    wrap.style.setProperty("--tilt", tilt.toFixed(3));
    inner.classList.toggle("flat", tilt === 0);
  }
  window.addEventListener("scroll", () => { if (!raf) raf = requestAnimationFrame(update); }, { passive: true });
  window.addEventListener("resize", update);
  update();
})();

// Kartu KPI miring mengikuti kursor.
if (!reduceMotion && matchMedia("(hover: hover)").matches) {
  document.querySelectorAll("[data-tilt]").forEach((card) => {
    card.addEventListener("pointermove", (e) => {
      const r = card.getBoundingClientRect();
      const x = (e.clientX - r.left) / r.width;
      const y = (e.clientY - r.top) / r.height;
      card.style.setProperty("--rx", `${(0.5 - y) * 10}deg`);
      card.style.setProperty("--ry", `${(x - 0.5) * 12}deg`);
      card.style.setProperty("--mx", `${x * 100}%`);
      card.style.setProperty("--my", `${y * 100}%`);
      card.classList.add("tilting");
    });
    card.addEventListener("pointerleave", () => {
      card.classList.remove("tilting");
      card.style.setProperty("--rx", "0deg");
      card.style.setProperty("--ry", "0deg");
    });
  });
}

// ---------- Judul bergerak ----------

// Pecah judul menjadi huruf-huruf agar tiap huruf bisa dianimasikan.
// --i = urutan huruf di seluruh judul (muncul satu per satu),
// --j = urutan huruf di baris aksen (gelombang cahaya berjalan dari kiri ke kanan).
(function splitTitle() {
  const lines = document.querySelectorAll("#hero-title [data-split]");
  const from = [220, 214, 255]; // #DCD6FF
  const to = [135, 117, 255];   // #8775FF
  let i = 0;
  lines.forEach((line) => {
    const accent = line.classList.contains("hero-accent");
    const text = line.textContent.trim();
    const letters = text.replace(/\s/g, "").length;
    let j = 0;
    line.textContent = "";
    line.setAttribute("aria-hidden", "true");
    text.split(" ").forEach((word, w) => {
      if (w > 0) line.append(" ");
      const wordEl = el("span", { class: "word" });
      for (const ch of word) {
        const c = el("span", { class: "ch", text: ch });
        c.style.setProperty("--i", i++);
        if (accent) {
          c.style.setProperty("--j", j);
          const t = letters > 1 ? j / (letters - 1) : 0;
          c.style.color = `rgb(${from.map((f, k) => Math.round(f + (to[k] - f) * t)).join(",")})`;
          j++;
        }
        wordEl.append(c);
      }
      line.append(wordEl);
    });
  });
})();

// Judul miring mengikuti posisi kursor di area hero.
if (!reduceMotion && matchMedia("(hover: hover)").matches) {
  const hero = document.querySelector(".hero");
  const title = $("#hero-title");
  hero.addEventListener("pointermove", (e) => {
    const r = hero.getBoundingClientRect();
    const x = (e.clientX - r.left) / r.width - 0.5;
    const y = (e.clientY - r.top) / r.height - 0.5;
    title.style.setProperty("--hy", `${x * 16}deg`);
    title.style.setProperty("--hx", `${-y * 12}deg`);
  });
  hero.addEventListener("pointerleave", () => {
    title.style.setProperty("--hy", "0deg");
    title.style.setProperty("--hx", "0deg");
  });
}

// Kata fasilitas di kalimat hero berganti-ganti dengan efek putar 3D.
(function rotateWords() {
  const box = $("#rotator");
  if (!box) return;
  const words = ["parkir", "hotel", "warung", "toilet", "penginapan", "restoran", "camping"];
  let idx = 0;
  let current = box.querySelector(".rot-word");
  box.style.width = `${current.offsetWidth}px`;
  if (reduceMotion) return;

  setInterval(() => {
    if (document.hidden) return;
    idx = (idx + 1) % words.length;
    const next = el("span", { class: "rot-word is-enter", text: words[idx] });
    box.append(next);
    box.style.width = `${next.offsetWidth}px`;
    const old = current;
    current = next;
    requestAnimationFrame(() => {
      next.classList.remove("is-enter");
      old.classList.add("is-out");
    });
    setTimeout(() => old.remove(), 600);
  }, 2200);
})();
