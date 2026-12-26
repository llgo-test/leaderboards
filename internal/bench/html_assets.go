package bench

const dashboardCSS = `
:root {
  --bg: #f8fafc;
  --surface: #ffffff;
  --surface-alt: #f1f5f9;
  --border: #e2e8f0;
  --text: #0f172a;
  --muted: #475569;
  --accent: #2563eb;
  --pass: #15803d;
  --fail: #b91c1c;
  --warn: #b45309;
  --shadow: 0 1px 3px rgba(15, 23, 42, 0.08);
}
[data-theme="dark"] {
  --bg: #0d1117;
  --surface: #161b22;
  --surface-alt: #1f2630;
  --border: #30363d;
  --text: #e6edf3;
  --muted: #8b949e;
  --accent: #58a6ff;
  --pass: #3fb950;
  --fail: #f85149;
  --warn: #d29922;
  --shadow: 0 1px 4px rgba(0, 0, 0, 0.35);
}
* { box-sizing: border-box; }
body {
  margin: 0;
  background: var(--bg);
  color: var(--text);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
  line-height: 1.45;
}
.wrap { max-width: 1280px; margin: 0 auto; padding: 20px 24px 48px; }
header {
  display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center;
  gap: 12px; margin-bottom: 18px; padding-bottom: 14px; border-bottom: 1px solid var(--border);
}
h1 { margin: 0; font-size: 22px; letter-spacing: -0.01em; }
.meta { font-size: 12px; color: var(--muted); margin-top: 4px; }
.header-actions { display: flex; gap: 8px; flex-wrap: wrap; }
button, select, input {
  font: inherit; font-size: 13px; color: var(--text);
  background: var(--surface); border: 1px solid var(--border);
  border-radius: 6px; padding: 6px 10px;
}
button { cursor: pointer; font-weight: 600; }
button:hover { border-color: var(--accent); }
button.active { background: var(--accent); color: #ffffff; border-color: var(--accent); }
.kpi-grid {
  display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 12px; margin-bottom: 18px;
}
.card {
  background: var(--surface); border: 1px solid var(--border);
  border-radius: 10px; padding: 14px 16px; box-shadow: var(--shadow);
  margin-bottom: 16px;
}
.kpi-label { font-size: 11px; text-transform: uppercase; letter-spacing: 0.04em; color: var(--muted); }
.kpi-val { font-size: 22px; font-weight: 700; margin-top: 4px; }
.kpi-sub { font-size: 12px; color: var(--muted); margin-top: 2px; }
.controls {
  display: flex; flex-wrap: wrap; gap: 12px; align-items: center;
  margin-bottom: 16px; padding: 12px 14px;
  background: var(--surface); border: 1px solid var(--border); border-radius: 10px;
}
.ctrl-group { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.ctrl-label { font-size: 12px; font-weight: 600; color: var(--muted); }
.section-title { margin: 0 0 10px; font-size: 16px; font-weight: 700; }
.chart-wrap { position: relative; overflow-x: auto; }
.tooltip {
  position: fixed; pointer-events: none; z-index: 99; display: none;
  background: var(--surface); color: var(--text); border: 1px solid var(--border);
  border-radius: 8px; padding: 8px 10px; font-size: 12px; box-shadow: 0 8px 20px rgba(0,0,0,0.2);
}
.two-col { display: grid; grid-template-columns: repeat(auto-fit, minmax(360px, 1fr)); gap: 16px; }
table { width: 100%; border-collapse: collapse; font-size: 13px; }
th, td { padding: 8px 10px; border-bottom: 1px solid var(--border); text-align: left; }
th { font-size: 12px; color: var(--muted); cursor: pointer; user-select: none; white-space: nowrap; }
th:hover { color: var(--accent); }
tr.clickable:hover { background: var(--surface-alt); cursor: pointer; }
.num { text-align: right; font-variant-numeric: tabular-nums; }
.badge {
  display: inline-block; padding: 2px 7px; border-radius: 999px;
  font-size: 11px; font-weight: 700;
}
.badge-pass { background: rgba(21,128,61,0.14); color: var(--pass); }
.badge-fail { background: rgba(185,28,28,0.14); color: var(--fail); }
.badge-unavail { background: rgba(100,116,139,0.16); color: var(--muted); }
.dot { display: inline-block; width: 9px; height: 9px; border-radius: 50%; margin-right: 6px; vertical-align: middle; }
.cmp-row { display: flex; align-items: center; gap: 10px; padding: 5px 0; border-bottom: 1px solid var(--border); font-size: 13px; }
.cmp-name { width: 150px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cmp-bar-bg { flex: 1; height: 14px; background: var(--surface-alt); border-radius: 4px; overflow: hidden; position: relative; }
.cmp-bar-fill { height: 100%; border-radius: 4px; }
.cmp-val { width: 110px; text-align: right; font-variant-numeric: tabular-nums; font-weight: 600; }
.inspector-empty { color: var(--muted); font-size: 13px; }
.hidden { display: none; }
`

const dashboardBodyHTML = `
<div class="wrap">
  <header>
    <div>
      <h1>LLGo Multi-Compiler Benchmark Dashboard</h1>
      <div class="meta" id="metaLine">Loading benchmark report...</div>
    </div>
    <div class="header-actions">
      <button id="btnFetchLatest" type="button" title="Fetch ./latest.json when hosted on GitHub Pages">Load latest.json</button>
      <label style="display:inline-flex;align-items:center;cursor:pointer;">
        <span style="padding:6px 10px;border:1px solid var(--border);border-radius:6px;background:var(--surface);font-size:13px;font-weight:600;">Import JSON</span>
        <input id="fileInput" type="file" accept=".json" class="hidden">
      </label>
      <button id="btnTheme" type="button">Toggle Theme</button>
    </div>
  </header>

  <section class="kpi-grid" id="kpiGrid"></section>

  <section class="controls">
    <div class="ctrl-group">
      <span class="ctrl-label">Dimension:</span>
      <select id="dimSelect"></select>
    </div>
    <div class="ctrl-group" id="familyPills">
      <span class="ctrl-label">Family:</span>
      <button type="button" data-fam="all" class="active">All</button>
      <button type="button" data-fam="go">Go Compilers</button>
      <button type="button" data-fam="systems">Systems</button>
      <button type="button" data-fam="verified">Verified</button>
    </div>
    <div class="ctrl-group">
      <span class="ctrl-label">Metric:</span>
      <select id="metricSelect">
        <option value="speedup">Speedup vs Go (higher is better)</option>
        <option value="median_ms">Median Time (ms, lower is better)</option>
        <option value="cold_build_ms">Cold Build Time (ms, lower is better)</option>
        <option value="warm_build_ms">Warm Build Time (ms, lower is better)</option>
        <option value="stripped_kib">Stripped Size (KiB, lower is better)</option>
        <option value="rss_kib">Peak RSS (KiB, lower is better)</option>
        <option value="wasm_raw_kib">Wasm32 Raw Size (KiB, lower is better)</option>
        <option value="wasm_gz_kib">Wasm32 Gzip Size (KiB, lower is better)</option>
      </select>
    </div>
    <div class="ctrl-group">
      <input id="searchInput" type="search" placeholder="Filter benchmark ID or title...">
    </div>
  </section>

  <section class="card">
    <h2 class="section-title" id="chartHeading">Interactive Comparison Chart</h2>
    <div class="chart-wrap" id="chartContainer"></div>
  </section>

  <section class="two-col">
    <div class="card">
      <h2 class="section-title">Side-by-Side 2-Compiler Comparator</h2>
      <div class="ctrl-group" style="margin-bottom:10px;">
        <select id="cmpA"></select>
        <span class="ctrl-label">vs</span>
        <select id="cmpB"></select>
      </div>
      <div id="cmpSummary" class="meta" style="margin-bottom:8px;"></div>
      <div id="cmpList"></div>
    </div>

    <div class="card">
      <h2 class="section-title">Sub-Benchmark Inspector</h2>
      <div id="inspectorBox" class="inspector-empty">Click any row in the results table below to inspect sub-benchmarks, ns/op, QPS/p99, and checksums.</div>
    </div>
  </section>

  <section class="card">
    <h2 class="section-title">Benchmark Results Table (Click Headers to Sort, Row to Inspect)</h2>
    <div style="overflow-x:auto;">
      <table id="resultsTable">
        <thead>
          <tr>
            <th data-sort="dimension">Dimension</th>
            <th data-sort="id">Benchmark</th>
            <th data-sort="compiler">Compiler</th>
            <th data-sort="family">Family</th>
            <th data-sort="status">Status</th>
            <th data-sort="speedup" class="num">vs Go</th>
            <th data-sort="median_ms" class="num">Median (ms)</th>
            <th data-sort="iqr_ms" class="num">IQR (ms)</th>
            <th data-sort="build_ms" class="num">Build (ms)</th>
            <th data-sort="size_kib" class="num">Size (KiB)</th>
            <th data-sort="rss_kib" class="num">Peak RSS</th>
            <th>Checksum</th>
          </tr>
        </thead>
        <tbody id="resultsBody"></tbody>
      </table>
    </div>
  </section>

  <section class="card">
    <h2 class="section-title">Registered Competitor Toolchain Matrix</h2>
    <div style="overflow-x:auto;">
      <table>
        <thead>
          <tr>
            <th>Compiler</th>
            <th>Family</th>
            <th>Language</th>
            <th>Status</th>
            <th>Detected Version / Install Note</th>
            <th>Wasm</th>
          </tr>
        </thead>
        <tbody id="inventoryBody"></tbody>
      </table>
    </div>
  </section>

  <section class="card hidden" id="isaCard">
    <h2 class="section-title">Hardware ISA Verification Audit</h2>
    <div style="overflow-x:auto;" id="isaTableWrap"></div>
  </section>
</div>
<div class="tooltip" id="tooltip"></div>
`

const dashboardJS = `
(function() {
  let payload = window.__EMBEDDED_DATA__ || { report: { benchmarks: [], compilers: [], compiler_info: [] } };
  let state = {
    dimension: "all",
    family: "all",
    metric: "speedup",
    search: "",
    sortKey: "dimension",
    sortDir: 1,
    selectedBenchId: null
  };

  const prefersDark = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.setAttribute("data-theme", prefersDark ? "dark" : "light");

  const el = (id) => document.getElementById(id);
  const esc = (s) => String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({ "&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;" }[c]));

  function getMetaMap(rep) {
    const map = {};
    const palette = ["#2563EB","#D97706","#059669","#7C3AED","#DC2626","#0891B2","#EA580C","#0D9488"];
    (rep.compiler_info || []).forEach((c) => { map[c.id] = c; });
    (rep.compilers || []).forEach((id, i) => {
      if (!map[id]) {
        map[id] = { id, display_name: id, family: "systems", language: id, color_hex: palette[i % palette.length], available: true, version: "" };
      }
    });
    return map;
  }

  function geomean(arr) {
    const valid = arr.filter((v) => v > 0 && isFinite(v));
    if (!valid.length) return 0;
    const sum = valid.reduce((a, b) => a + Math.log(b), 0);
    return Math.exp(sum / valid.length);
  }

  function metricValue(b, r, metric) {
    if (r.status !== "PASS") return null;
    switch (metric) {
      case "speedup": return r.speedup_vs_go > 0 ? r.speedup_vs_go : null;
      case "median_ms": return r.median_ms > 0 ? r.median_ms : null;
      case "cold_build_ms": return (r.cold_build_ms || r.build_ms) > 0 ? (r.cold_build_ms || r.build_ms) : null;
      case "warm_build_ms": return r.warm_build_ms > 0 ? r.warm_build_ms : null;
      case "stripped_kib": return (!b.wasm && r.stripped_bytes > 0) ? r.stripped_bytes / 1024 : null;
      case "rss_kib": return r.max_rss_kb > 0 ? r.max_rss_kb : null;
      case "wasm_raw_kib": return r.wasm_bytes > 0 ? r.wasm_bytes / 1024 : null;
      case "wasm_gz_kib": return r.wasm_gzip_bytes > 0 ? r.wasm_gzip_bytes / 1024 : null;
      default: return null;
    }
  }

  function formatMetric(v, metric) {
    if (v == null) return "-";
    if (metric === "speedup") return v.toFixed(2) + "x";
    if (metric.endsWith("_ms")) return v.toFixed(1) + " ms";
    if (metric.endsWith("_kib")) return v >= 1024 ? (v / 1024).toFixed(2) + " MiB" : v.toFixed(1) + " KiB";
    return v.toFixed(2);
  }

  function initSelectors() {
    const rep = payload.report || { benchmarks: [], compilers: [] };
    const meta = getMetaMap(rep);
    const dims = Array.from(new Set((rep.benchmarks || []).map((b) => b.dimension))).sort();
    el("dimSelect").innerHTML = '<option value="all">All Dimensions</option>' +
      dims.map((d) => '<option value="' + esc(d) + '">' + esc(d) + '</option>').join("");

    const activeComps = Array.from(new Set((rep.compilers || [])));
    const opts = activeComps.map((c) => '<option value="' + esc(c) + '">' + esc((meta[c] && meta[c].display_name) || c) + '</option>').join("");
    el("cmpA").innerHTML = opts;
    el("cmpB").innerHTML = opts;
    if (activeComps.includes("llgo")) el("cmpA").value = "llgo";
    if (activeComps.includes("go")) el("cmpB").value = "go";
    else if (activeComps.length > 1) el("cmpB").value = activeComps[1];
  }

  function renderKPIs(rep, meta) {
    const benches = rep.benchmarks || [];
    let verified = 0, mismatches = 0;
    benches.forEach((b) => {
      const pass = (b.compilers || []).some((r) => r.status === "PASS");
      const mm = (b.compilers || []).filter((r) => r.status === "MISMATCH").length;
      mismatches += mm;
      if (pass && mm === 0) verified++;
    });

    const byComp = {};
    benches.forEach((b) => {
      (b.compilers || []).forEach((r) => {
        if (r.status === "PASS" && r.speedup_vs_go > 0) {
          (byComp[r.compiler] = byComp[r.compiler] || []).push(r.speedup_vs_go);
        }
      });
    });
    let bestComp = "-", bestGM = 0;
    Object.keys(byComp).forEach((c) => {
      const g = geomean(byComp[c]);
      if (g > bestGM) { bestGM = g; bestComp = c; }
    });
    const llgoGM = geomean(byComp["llgo"] || byComp["llgo-o3"] || []);
    const installedCount = (rep.compiler_info || []).filter((c) => c.available).length;
    const totalReg = (rep.compiler_info || []).length || (rep.compilers || []).length;

    el("metaLine").textContent = [
      rep.goos + "/" + rep.goarch,
      rep.host_cpu || "",
      "runs=" + rep.runs + ", warmup=" + rep.warmup + (rep.quick ? ", quick" : ""),
      rep.timestamp || ""
    ].filter(Boolean).join(" | ");

    el("kpiGrid").innerHTML = [
      kpiCard("Checksum Parity", verified + " / " + benches.length, mismatches === 0 ? "Zero-Hack bit-identical" : mismatches + " mismatch(es)"),
      kpiCard("LLGo Geomean vs Go", llgoGM > 0 ? llgoGM.toFixed(2) + "x" : "n/a", "Across passing Go benchmarks"),
      kpiCard("Fastest Overall", bestGM > 0 ? bestGM.toFixed(2) + "x" : "n/a", bestComp !== "-" ? ((meta[bestComp] && meta[bestComp].display_name) || bestComp) : "No baseline"),
      kpiCard("Toolchains Detected", installedCount + " / " + totalReg, "From registry/compilers.json")
    ].join("");
  }

  function kpiCard(label, val, sub) {
    return '<div class="card" style="margin-bottom:0;"><div class="kpi-label">' + esc(label) +
      '</div><div class="kpi-val">' + esc(val) + '</div><div class="kpi-sub">' + esc(sub) + '</div></div>';
  }

  function filteredBenchmarks(rep) {
    const q = state.search.trim().toLowerCase();
    return (rep.benchmarks || []).filter((b) => {
      if (state.dimension !== "all" && b.dimension !== state.dimension) return false;
      if (q && !(b.id.toLowerCase().includes(q) || (b.title || "").toLowerCase().includes(q))) return false;
      return true;
    });
  }

  function renderChart(rep, meta, benches) {
    const groups = [];
    const legendSet = new Set();
    let maxV = state.metric === "speedup" ? 1.0 : 0;

    benches.forEach((b) => {
      const items = [];
      (b.compilers || []).forEach((r) => {
        const fam = r.compiler_family || (meta[r.compiler] && meta[r.compiler].family) || "systems";
        if (state.family !== "all" && fam !== state.family) return;
        const v = metricValue(b, r, state.metric);
        if (v == null) return;
        legendSet.add(r.compiler);
        if (v > maxV) maxV = v;
        items.push({ bench: b, run: r, value: v, meta: meta[r.compiler] || { display_name: r.compiler, color_hex: "#2563EB" } });
      });
      if (items.length) groups.push({ bench: b, items });
    });

    if (!groups.length) {
      el("chartContainer").innerHTML = '<div class="inspector-empty">No passing results match the current filter and metric.</div>';
      return;
    }

    const width = 940, labelW = 165, rightPad = 110, plotW = width - labelW - rightPad;
    const barH = 18, barGap = 4, groupGap = 16;
    const legend = Array.from(legendSet);
    const legendH = Math.ceil(legend.length / 6) * 22 + 12;
    let bodyH = 0;
    groups.forEach((g) => { bodyH += g.items.length * (barH + barGap) + groupGap; });
    const height = legendH + bodyH + 26;
    const axisMax = maxV * 1.12;

    let svg = '<svg width="100%" viewBox="0 0 ' + width + ' ' + height + '" style="max-width:' + width + 'px;display:block;">';
    legend.forEach((c, i) => {
      const m = meta[c] || { display_name: c, color_hex: "#2563EB" };
      const lx = 10 + (i % 6) * 152, ly = 16 + Math.floor(i / 6) * 20;
      svg += '<rect x="' + lx + '" y="' + (ly - 9) + '" width="10" height="10" rx="2" fill="' + esc(m.color_hex) + '"/>';
      svg += '<text x="' + (lx + 15) + '" y="' + ly + '" font-size="11" fill="currentColor">' + esc(m.display_name) + '</text>';
    });

    if (state.metric === "speedup" && axisMax >= 1) {
      const rx = labelW + (1 / axisMax) * plotW;
      svg += '<line x1="' + rx.toFixed(1) + '" y1="' + legendH + '" x2="' + rx.toFixed(1) + '" y2="' + (height - 18) + '" stroke="currentColor" stroke-dasharray="4,3" opacity="0.4"/>';
    }

    let y = legendH;
    groups.forEach((g, gi) => {
      const gh = g.items.length * (barH + barGap) - barGap;
      svg += '<text x="' + (labelW - 10) + '" y="' + (y + gh / 2 + 4) + '" text-anchor="end" font-size="12" font-weight="600" fill="currentColor">' + esc(g.bench.id) + '</text>';
      g.items.forEach((it, bi) => {
        const by = y + bi * (barH + barGap);
        const bw = Math.max(3, (it.value / axisMax) * plotW);
        const tip = encodeURIComponent(JSON.stringify({
          b: it.bench.id, c: it.meta.display_name, v: formatMetric(it.value, state.metric),
          med: it.run.median_ms.toFixed(2), iqr: it.run.iqr_ms.toFixed(2),
          bld: (it.run.cold_build_ms || it.run.build_ms).toFixed(0),
          sz: (it.run.stripped_bytes / 1024).toFixed(1), rss: it.run.max_rss_kb, ck: it.run.checksum
        }));
        svg += '<rect class="bar-hit" data-tip="' + tip + '" data-bid="' + esc(it.bench.id) + '" x="' + labelW + '" y="' + by + '" width="' + bw.toFixed(1) + '" height="' + barH + '" rx="3" fill="' + esc(it.meta.color_hex) + '" style="cursor:pointer;"/>';
        svg += '<text x="' + (labelW + bw + 6).toFixed(1) + '" y="' + (by + 13) + '" font-size="11" font-weight="600" fill="currentColor">' + esc(formatMetric(it.value, state.metric)) + '</text>';
      });
      y += gh + groupGap;
    });
    svg += '</svg>';
    el("chartContainer").innerHTML = svg;

    const tooltip = el("tooltip");
    el("chartContainer").querySelectorAll(".bar-hit").forEach((rect) => {
      rect.addEventListener("mousemove", (ev) => {
        const d = JSON.parse(decodeURIComponent(rect.getAttribute("data-tip")));
        tooltip.innerHTML = '<strong>' + esc(d.b) + ' / ' + esc(d.c) + '</strong><br>' +
          'Metric: <b>' + esc(d.v) + '</b><br>' +
          'Median: ' + esc(d.med) + ' ms (IQR ' + esc(d.iqr) + ' ms)<br>' +
          'Build: ' + esc(d.bld) + ' ms | Size: ' + esc(d.sz) + ' KiB | RSS: ' + esc(d.rss) + ' KiB<br>' +
          'Checksum: <code>' + esc(d.ck) + '</code>';
        tooltip.style.display = "block";
        tooltip.style.left = (ev.clientX + 14) + "px";
        tooltip.style.top = (ev.clientY + 14) + "px";
      });
      rect.addEventListener("mouseleave", () => { tooltip.style.display = "none"; });
      rect.addEventListener("click", () => {
        state.selectedBenchId = rect.getAttribute("data-bid");
        renderInspector(rep);
      });
    });
  }

  function renderComparator(rep, meta, benches) {
    const a = el("cmpA").value, b = el("cmpB").value;
    if (!a || !b) { el("cmpList").innerHTML = ""; return; }
    const ratios = [];
    let wins = 0, losses = 0, ties = 0;
    const rows = [];
    benches.forEach((bm) => {
      const ra = (bm.compilers || []).find((x) => x.compiler === a && x.status === "PASS" && x.median_ms > 0);
      const rb = (bm.compilers || []).find((x) => x.compiler === b && x.status === "PASS" && x.median_ms > 0);
      if (!ra || !rb) return;
      const ratio = rb.median_ms / ra.median_ms; // >1 means A is faster than B
      ratios.push(ratio);
      if (ratio > 1.03) wins++;
      else if (ratio < 0.97) losses++;
      else ties++;
      rows.push({ id: bm.id, ratio, aMS: ra.median_ms, bMS: rb.median_ms });
    });
    const gm = geomean(ratios);
    const nameA = (meta[a] && meta[a].display_name) || a;
    const nameB = (meta[b] && meta[b].display_name) || b;
    el("cmpSummary").textContent = rows.length
      ? nameA + " vs " + nameB + ": Geomean " + gm.toFixed(2) + "x faster (" + wins + "W / " + ties + "T / " + losses + "L across " + rows.length + " shared benchmarks)"
      : "No shared passing benchmarks between " + nameA + " and " + nameB + ".";
    const maxR = Math.max(2, ...rows.map((r) => r.ratio));
    el("cmpList").innerHTML = rows.map((r) => {
      const pct = Math.min(100, (r.ratio / maxR) * 100);
      const col = r.ratio >= 1.0 ? ((meta[a] && meta[a].color_hex) || "#2563EB") : "#94a3b8";
      return '<div class="cmp-row"><span class="cmp-name">' + esc(r.id) + '</span>' +
        '<div class="cmp-bar-bg"><div class="cmp-bar-fill" style="width:' + pct.toFixed(1) + '%;background:' + esc(col) + ';"></div></div>' +
        '<span class="cmp-val">' + r.ratio.toFixed(2) + 'x</span></div>';
    }).join("");
  }

  function renderTable(rep, meta, benches) {
    const rows = [];
    benches.forEach((b) => {
      (b.compilers || []).forEach((r) => {
        if (r.status === "SKIP") return;
        const fam = r.compiler_family || (meta[r.compiler] && meta[r.compiler].family) || "systems";
        if (state.family !== "all" && fam !== state.family) return;
        rows.push({
          dimension: b.dimension, id: b.id, compiler: r.compiler, family: fam,
          status: r.status, speedup: r.speedup_vs_go || 0, median_ms: r.median_ms || 0,
          iqr_ms: r.iqr_ms || 0, build_ms: r.cold_build_ms || r.build_ms || 0,
          size_kib: (r.stripped_bytes || 0) / 1024, rss_kib: r.max_rss_kb || 0,
          checksum: r.checksum || r.error || "", color: (meta[r.compiler] && meta[r.compiler].color_hex) || "#64748b"
        });
      });
    });

    rows.sort((x, y) => {
      const xv = x[state.sortKey], yv = y[state.sortKey];
      if (typeof xv === "number" && typeof yv === "number") return (xv - yv) * state.sortDir;
      return String(xv).localeCompare(String(yv)) * state.sortDir;
    });

    el("resultsBody").innerHTML = rows.map((r) => {
      const badgeCls = r.status === "PASS" ? "badge-pass" : (r.status === "UNAVAILABLE" ? "badge-unavail" : "badge-fail");
      return '<tr class="clickable" data-bid="' + esc(r.id) + '">' +
        '<td>' + esc(r.dimension) + '</td>' +
        '<td><code>' + esc(r.id) + '</code></td>' +
        '<td><span class="dot" style="background:' + esc(r.color) + '"></span>' + esc(r.compiler) + '</td>' +
        '<td><code>' + esc(r.family) + '</code></td>' +
        '<td><span class="badge ' + badgeCls + '">' + esc(r.status) + '</span></td>' +
        '<td class="num">' + (r.speedup > 0 ? r.speedup.toFixed(2) + 'x' : '-') + '</td>' +
        '<td class="num">' + (r.median_ms > 0 ? r.median_ms.toFixed(2) : '-') + '</td>' +
        '<td class="num">' + (r.iqr_ms > 0 ? r.iqr_ms.toFixed(2) : '-') + '</td>' +
        '<td class="num">' + (r.build_ms > 0 ? r.build_ms.toFixed(0) : '-') + '</td>' +
        '<td class="num">' + (r.size_kib > 0 ? r.size_kib.toFixed(1) : '-') + '</td>' +
        '<td class="num">' + (r.rss_kib > 0 ? r.rss_kib : '-') + '</td>' +
        '<td><code>' + esc(String(r.checksum).slice(0, 24)) + '</code></td></tr>';
    }).join("");

    el("resultsBody").querySelectorAll("tr").forEach((tr) => {
      tr.addEventListener("click", () => {
        state.selectedBenchId = tr.getAttribute("data-bid");
        renderInspector(rep);
      });
    });
  }

  function renderInspector(rep) {
    const box = el("inspectorBox");
    if (!state.selectedBenchId) return;
    const b = (rep.benchmarks || []).find((x) => x.id === state.selectedBenchId);
    if (!b) return;
    const passRuns = (b.compilers || []).filter((r) => r.status === "PASS");
    const subNames = [];
    passRuns.forEach((r) => (r.sub_results || []).forEach((s) => { if (!subNames.includes(s.name)) subNames.push(s.name); }));
    if (!subNames.length) {
      box.innerHTML = '<strong>' + esc(b.id) + '</strong> (' + esc(b.title) + ')<br><span class="meta">Ref checksum: <code>' + esc(b.ref_checksum) + '</code>. No multi-subcase breakdown reported.</span>';
      return;
    }
    let html = '<div style="margin-bottom:8px;"><strong>' + esc(b.id) + '</strong> -- ' + esc(b.title) + '</div>';
    html += '<table><thead><tr><th>Subcase</th>' + passRuns.map((r) => '<th class="num">' + esc(r.compiler) + '</th>').join("") + '</tr></thead><tbody>';
    subNames.forEach((sn) => {
      html += '<tr><td><code>' + esc(sn) + '</code></td>';
      passRuns.forEach((r) => {
        const sr = (r.sub_results || []).find((x) => x.name === sn);
        let txt = "-";
        if (sr) {
          if (sr.extras && sr.extras.qps) txt = sr.extras.qps + " qps" + (sr.extras.p99_us ? " (p99=" + sr.extras.p99_us + "us)" : "");
          else if (sr.ns_per_op > 0) txt = sr.ns_per_op < 1000 ? sr.ns_per_op.toFixed(2) + " ns/op" : (sr.ns_per_op / 1000).toFixed(2) + " us/op";
          else if (sr.elapsed_ns > 0) txt = (sr.elapsed_ns / 1e6).toFixed(2) + " ms";
        }
        html += '<td class="num">' + esc(txt) + '</td>';
      });
      html += '</tr>';
    });
    html += '</tbody></table>';
    box.innerHTML = html;
  }

  function renderInventory(rep) {
    const list = rep.compiler_info || [];
    el("inventoryBody").innerHTML = list.map((c) => {
      const badge = c.available ? '<span class="badge badge-pass">INSTALLED</span>' : '<span class="badge badge-unavail">UNAVAILABLE</span>';
      const detail = c.available ? '<code>' + esc(c.version) + '</code>' : esc(c.install_recipe || "Not installed on host");
      return '<tr><td><span class="dot" style="background:' + esc(c.color_hex) + '"></span><strong>' + esc(c.display_name) + '</strong> (<code>' + esc(c.id) + '</code>)</td>' +
        '<td><code>' + esc(c.family) + '</code></td><td>' + esc(c.language) + '</td><td>' + badge + '</td><td>' + detail + '</td><td>' + (c.wasm_supported ? "yes" : "no") + '</td></tr>';
    }).join("");
  }

  function renderISA() {
    const isa = payload.isa_audit;
    if (!isa || !isa.results || !isa.results.length) { el("isaCard").classList.add("hidden"); return; }
    el("isaCard").classList.remove("hidden");
    let html = '<table><thead><tr><th>Rule</th><th>Benchmark</th><th>Feature</th>' +
      (isa.compilers || []).map((c) => '<th>' + esc(c) + '</th>').join("") + '</tr></thead><tbody>';
    isa.results.forEach((r) => {
      html += '<tr><td><code>' + esc(r.rule_id) + '</code></td><td><code>' + esc(r.benchmark) + '</code></td><td>' + esc(r.feature) + '</td>';
      (isa.compilers || []).forEach((c) => {
        const cell = (r.cells || []).find((x) => x.compiler === c);
        if (!cell) { html += '<td>-</td>'; return; }
        const cls = cell.status === "PASS" ? "badge-pass" : "badge-fail";
        html += '<td><span class="badge ' + cls + '">' + esc(cell.status) + '</span> ' + esc(cell.detail || "") + '</td>';
      });
      html += '</tr>';
    });
    html += '</tbody></table>';
    el("isaTableWrap").innerHTML = html;
  }

  function renderAll() {
    const rep = payload.report || { benchmarks: [], compilers: [], compiler_info: [] };
    const meta = getMetaMap(rep);
    const benches = filteredBenchmarks(rep);
    renderKPIs(rep, meta);
    renderChart(rep, meta, benches);
    renderComparator(rep, meta, benches);
    renderTable(rep, meta, benches);
    renderInventory(rep);
    renderISA();
    if (!state.selectedBenchId && benches.length) {
      state.selectedBenchId = benches[0].id;
      renderInspector(rep);
    }
  }

  el("dimSelect").addEventListener("change", (e) => { state.dimension = e.target.value; renderAll(); });
  el("metricSelect").addEventListener("change", (e) => { state.metric = e.target.value; renderAll(); });
  el("searchInput").addEventListener("input", (e) => { state.search = e.target.value; renderAll(); });
  el("cmpA").addEventListener("change", renderAll);
  el("cmpB").addEventListener("change", renderAll);
  el("familyPills").querySelectorAll("button").forEach((btn) => {
    btn.addEventListener("click", () => {
      el("familyPills").querySelectorAll("button").forEach((b) => b.classList.remove("active"));
      btn.classList.add("active");
      state.family = btn.getAttribute("data-fam");
      renderAll();
    });
  });
  document.querySelectorAll("#resultsTable th[data-sort]").forEach((th) => {
    th.addEventListener("click", () => {
      const k = th.getAttribute("data-sort");
      if (state.sortKey === k) state.sortDir *= -1;
      else { state.sortKey = k; state.sortDir = 1; }
      renderAll();
    });
  });
  el("btnTheme").addEventListener("click", () => {
    const cur = document.documentElement.getAttribute("data-theme");
    document.documentElement.setAttribute("data-theme", cur === "dark" ? "light" : "dark");
  });
  el("btnFetchLatest").addEventListener("click", async () => {
    try {
      const res = await fetch("./latest.json");
      if (!res.ok) throw new Error("HTTP " + res.status);
      const data = await res.json();
      payload = data.report ? data : { report: data, isa_audit: payload.isa_audit };
      initSelectors();
      renderAll();
    } catch (err) {
      alert("Could not fetch ./latest.json: " + err.message);
    }
  });
  el("fileInput").addEventListener("change", (ev) => {
    const f = ev.target.files && ev.target.files[0];
    if (!f) return;
    const reader = new FileReader();
    reader.onload = () => {
      try {
        const data = JSON.parse(String(reader.result));
        payload = data.report ? data : { report: data, isa_audit: payload.isa_audit };
        initSelectors();
        renderAll();
      } catch (err) {
        alert("Invalid JSON file: " + err.message);
      }
    };
    reader.readAsText(f);
  });

  initSelectors();
  renderAll();
})();
`
