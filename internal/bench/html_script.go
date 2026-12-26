package bench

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
  const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" });

  const METRIC_META = {
    speedup: { label: "Speedup vs Go", unit: "x", higher: true, axis: "Speedup vs Go (x, higher is better \u2191)" },
    median_ms: { label: "Median Execution Time", unit: "ms", higher: false, axis: "Median Time (ms, lower is better \u2193)" },
    cold_build_ms: { label: "Cold Build Time", unit: "ms", higher: false, axis: "Cold Build Time (ms, lower is better \u2193)" },
    warm_build_ms: { label: "Warm Cached Build Time", unit: "ms", higher: false, axis: "Warm Build Time (ms, lower is better \u2193)" },
    stripped_kib: { label: "Stripped Binary Size", unit: "KiB/MiB", higher: false, axis: "Binary Size (lower is better \u2193)" },
    rss_kib: { label: "Peak RSS Memory", unit: "KiB/MiB", higher: false, axis: "Peak RSS Memory (lower is better \u2193)" },
    wasm_raw_kib: { label: "Wasm32 Raw Size", unit: "KiB/MiB", higher: false, axis: "Wasm32 Raw Size (lower is better \u2193)" },
    wasm_gz_kib: { label: "Wasm32 Gzip-9 Size", unit: "KiB/MiB", higher: false, axis: "Wasm32 Gzip-9 Size (lower is better \u2193)" }
  };

  function formatKiB(kib) {
    if (!kib || kib <= 0) return "-";
    return kib >= 1024 ? (kib / 1024).toFixed(2) + " MiB" : kib.toFixed(1) + " KiB";
  }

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
      kpiCard("LLGo Geomean vs Go", llgoGM > 0 ? llgoGM.toFixed(2) + "x" : "n/a", "\u2191 Higher is better (1.00x = Go gc)"),
      kpiCard("Fastest Overall", bestGM > 0 ? bestGM.toFixed(2) + "x" : "n/a", (bestComp !== "-" ? ((meta[bestComp] && meta[bestComp].display_name) || bestComp) : "No baseline") + " \u00b7 \u2191 Higher is better"),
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
    const mm = METRIC_META[state.metric] || { label: state.metric, unit: "", higher: false, axis: state.metric };
    const dirBadge = mm.higher
      ? '<span class="dir-badge dir-up">&uarr; Higher is better</span>'
      : '<span class="dir-badge dir-down">&darr; Lower is better</span>';
    el("chartHeading").innerHTML = 'Interactive Comparison: ' + esc(mm.label) + ' (' + esc(mm.unit) + ') ' + dirBadge;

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

    const width = 940, labelW = 165, rightPad = 120, plotW = width - labelW - rightPad;
    const barH = 18, barGap = 4, groupGap = 16;
    const legend = Array.from(legendSet);
    const legendH = Math.ceil(legend.length / 6) * 22 + 24;
    let bodyH = 0;
    groups.forEach((g) => { bodyH += g.items.length * (barH + barGap) + groupGap; });
    const plotBottom = legendH + bodyH - groupGap / 2;
    const height = plotBottom + 44;
    const axisMax = maxV * 1.12;

    let svg = '<svg width="100%" viewBox="0 0 ' + width + ' ' + height + '" style="max-width:' + width + 'px;display:block;">';
    legend.forEach((c, i) => {
      const m = meta[c] || { display_name: c, color_hex: "#2563EB" };
      const lx = 10 + (i % 6) * 152, ly = 16 + Math.floor(i / 6) * 20;
      svg += '<rect x="' + lx + '" y="' + (ly - 9) + '" width="10" height="10" rx="2" fill="' + esc(m.color_hex) + '"/>';
      svg += '<text x="' + (lx + 15) + '" y="' + ly + '" font-size="11" fill="currentColor">' + esc(m.display_name) + '</text>';
    });

    for (let t = 0; t <= 4; t++) {
      const tv = (axisMax * t) / 4;
      const gx = labelW + (t / 4) * plotW;
      svg += '<line x1="' + gx.toFixed(1) + '" y1="' + (legendH - 4) + '" x2="' + gx.toFixed(1) + '" y2="' + plotBottom.toFixed(1) + '" stroke="currentColor" opacity="0.1"/>';
      svg += '<text x="' + gx.toFixed(1) + '" y="' + (plotBottom + 15).toFixed(1) + '" text-anchor="middle" font-size="10" fill="currentColor" opacity="0.65">' + esc(formatMetric(tv, state.metric)) + '</text>';
    }
    svg += '<text x="' + (labelW + plotW / 2).toFixed(1) + '" y="' + (plotBottom + 33).toFixed(1) + '" text-anchor="middle" font-size="11" fill="currentColor" opacity="0.72">' + esc(mm.axis) + '</text>';

    if (state.metric === "speedup" && axisMax >= 1) {
      const rx = labelW + (1 / axisMax) * plotW;
      svg += '<line x1="' + rx.toFixed(1) + '" y1="' + (legendH - 4) + '" x2="' + rx.toFixed(1) + '" y2="' + plotBottom.toFixed(1) + '" stroke="currentColor" stroke-dasharray="4,3" opacity="0.45"/>';
      svg += '<text x="' + rx.toFixed(1) + '" y="' + (legendH - 8) + '" text-anchor="middle" font-size="10" fill="currentColor" opacity="0.72">1.00x Go</text>';
    }

    let y = legendH;
    groups.forEach((g) => {
      const gh = g.items.length * (barH + barGap) - barGap;
      svg += '<text x="' + (labelW - 10) + '" y="' + (y + gh / 2 + 4) + '" text-anchor="end" font-size="12" font-weight="600" fill="currentColor">' + esc(g.bench.id) + '</text>';
      g.items.forEach((it, bi) => {
        const by = y + bi * (barH + barGap);
        const bw = Math.max(3, (it.value / axisMax) * plotW);
        const coldB = (it.run.cold_build_ms || it.run.build_ms || 0).toFixed(0);
        const warmB = it.run.warm_build_ms > 0 ? it.run.warm_build_ms.toFixed(0) : "";
        const szTxt = it.bench.wasm
          ? formatKiB((it.run.wasm_bytes || 0) / 1024) + " raw / " + formatKiB((it.run.wasm_gzip_bytes || 0) / 1024) + " gz"
          : formatKiB((it.run.stripped_bytes || 0) / 1024);
        const tip = encodeURIComponent(JSON.stringify({
          b: it.bench.id, c: it.meta.display_name, v: formatMetric(it.value, state.metric),
          mLabel: mm.label, mDir: mm.higher ? "\u2191 higher is better" : "\u2193 lower is better",
          med: it.run.median_ms.toFixed(2), iqr: it.run.iqr_ms.toFixed(2),
          bld: warmB ? coldB + " ms cold / " + warmB + " ms warm" : coldB + " ms cold",
          sz: szTxt, rss: formatKiB(it.run.max_rss_kb || 0), ck: it.run.checksum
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
          esc(d.mLabel) + ': <b>' + esc(d.v) + '</b> (' + esc(d.mDir) + ')<br>' +
          'Median: ' + esc(d.med) + ' ms (IQR ' + esc(d.iqr) + ' ms \u2193)<br>' +
          'Build: ' + esc(d.bld) + ' (\u2193) | Size: ' + esc(d.sz) + ' (\u2193) | RSS: ' + esc(d.rss) + ' (\u2193)<br>' +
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
      ? nameA + " vs " + nameB + ": Geomean " + gm.toFixed(2) + "x (" + wins + "W / " + ties + "T / " + losses + "L across " + rows.length + " shared; ratio = Time(B)/Time(A), >1.00x means " + nameA + " is faster)"
      : "No shared passing benchmarks between " + nameA + " and " + nameB + ".";
    const maxR = Math.max(2, ...rows.map((r) => r.ratio));
    el("cmpList").innerHTML = rows.map((r) => {
      const pct = Math.min(100, (r.ratio / maxR) * 100);
      const col = r.ratio >= 1.0 ? ((meta[a] && meta[a].color_hex) || "#2563EB") : "#94a3b8";
      return '<div class="cmp-row"><span class="cmp-name">' + esc(r.id) + '</span>' +
        '<div class="cmp-bar-bg"><div class="cmp-bar-fill" style="width:' + pct.toFixed(1) + '%;background:' + esc(col) + ';"></div></div>' +
        '<span class="cmp-val">' + r.ratio.toFixed(2) + 'x<span class="cmp-times">(' + r.aMS.toFixed(1) + ' vs ' + r.bMS.toFixed(1) + ' ms)</span></span></div>';
    }).join("");
  }

  function renderTable(rep, meta, benches) {
    const rows = [];
    benches.forEach((b) => {
      (b.compilers || []).forEach((r) => {
        if (r.status === "SKIP") return;
        const fam = r.compiler_family || (meta[r.compiler] && meta[r.compiler].family) || "systems";
        if (state.family !== "all" && fam !== state.family) return;
        const coldB = r.cold_build_ms || r.build_ms || 0;
        const warmB = r.warm_build_ms || 0;
        const sizeKiB = b.wasm ? (r.wasm_bytes || 0) / 1024 : (r.stripped_bytes || 0) / 1024;
        const gzKiB = b.wasm ? (r.wasm_gzip_bytes || 0) / 1024 : 0;
        rows.push({
          dimension: b.dimension, id: b.id, compiler: r.compiler, family: fam, wasm: !!b.wasm,
          status: r.status, speedup: r.speedup_vs_go || 0, median_ms: r.median_ms || 0,
          iqr_ms: r.iqr_ms || 0, build_ms: coldB, warm_build_ms: warmB,
          size_kib: sizeKiB, gz_kib: gzKiB, rss_kib: r.max_rss_kb || 0,
          checksum: r.checksum || r.error || "", color: (meta[r.compiler] && meta[r.compiler].color_hex) || "#64748b"
        });
      });
    });

    rows.sort((x, y) => {
      const xv = x[state.sortKey], yv = y[state.sortKey];
      if (typeof xv === "number" && typeof yv === "number") return (xv - yv) * state.sortDir;
      return collator.compare(String(xv), String(yv)) * state.sortDir;
    });

    document.querySelectorAll("#resultsTable thead th").forEach((th) => {
      if (th.getAttribute("data-sort") === state.sortKey) {
        th.setAttribute("aria-sort", state.sortDir === 1 ? "ascending" : "descending");
      } else {
        th.removeAttribute("aria-sort");
      }
    });

    el("resultsBody").innerHTML = rows.map((r) => {
      const badgeCls = r.status === "PASS" ? "badge-pass" : (r.status === "UNAVAILABLE" ? "badge-unavail" : "badge-fail");
      const buildTxt = r.build_ms > 0
        ? (r.warm_build_ms > 0 ? r.build_ms.toFixed(0) + " / " + r.warm_build_ms.toFixed(0) + " ms" : r.build_ms.toFixed(0) + " ms")
        : "-";
      const sizeTxt = r.size_kib > 0
        ? (r.wasm && r.gz_kib > 0 ? formatKiB(r.size_kib) + " (" + formatKiB(r.gz_kib) + " gz)" : formatKiB(r.size_kib))
        : "-";
      const rssTxt = r.rss_kib > 0 ? formatKiB(r.rss_kib) : "-";
      return '<tr class="clickable" data-bid="' + esc(r.id) + '">' +
        '<td>' + esc(r.dimension) + '</td>' +
        '<td><code>' + esc(r.id) + '</code></td>' +
        '<td><span class="dot" style="background:' + esc(r.color) + '"></span>' + esc(r.compiler) + '</td>' +
        '<td><code>' + esc(r.family) + '</code></td>' +
        '<td><span class="badge ' + badgeCls + '">' + esc(r.status) + '</span></td>' +
        '<td class="num" data-value="' + r.speedup + '">' + (r.speedup > 0 ? r.speedup.toFixed(2) + 'x' : '-') + '</td>' +
        '<td class="num" data-value="' + r.median_ms + '">' + (r.median_ms > 0 ? r.median_ms.toFixed(2) + ' ms' : '-') + '</td>' +
        '<td class="num" data-value="' + r.iqr_ms + '">' + (r.iqr_ms > 0 ? r.iqr_ms.toFixed(2) + ' ms' : '-') + '</td>' +
        '<td class="num" data-value="' + r.build_ms + '">' + esc(buildTxt) + '</td>' +
        '<td class="num" data-value="' + r.size_kib + '">' + esc(sizeTxt) + '</td>' +
        '<td class="num" data-value="' + r.rss_kib + '" title="' + (r.rss_kib > 0 ? r.rss_kib + ' KiB' : '') + '">' + esc(rssTxt) + '</td>' +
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
    html += '<div style="overflow-x:auto;"><table><thead><tr><th scope="col">Subcase</th><th scope="col">Unit / Goal</th>' + passRuns.map((r) => '<th scope="col" class="num">' + esc(r.compiler) + '</th>').join("") + '</tr></thead><tbody>';
    subNames.forEach((sn) => {
      let hasQPS = false, hasP99 = false, hasNS = false, hasUS = false, hasMS = false;
      let bestVal = null, bestComp = "";
      passRuns.forEach((r) => {
        const sr = (r.sub_results || []).find((x) => x.name === sn);
        if (!sr) return;
        if (sr.extras && sr.extras.qps) {
          hasQPS = true;
          if (sr.extras.p99_us) hasP99 = true;
          const q = parseFloat(sr.extras.qps);
          if (isFinite(q) && (bestVal === null || q > bestVal)) { bestVal = q; bestComp = r.compiler; }
        } else if (sr.ns_per_op > 0) {
          if (sr.ns_per_op >= 1000) hasUS = true; else hasNS = true;
          if (bestVal === null || sr.ns_per_op < bestVal) { bestVal = sr.ns_per_op; bestComp = r.compiler; }
        } else if (sr.elapsed_ns > 0) {
          hasMS = true;
          if (bestVal === null || sr.elapsed_ns < bestVal) { bestVal = sr.elapsed_ns; bestComp = r.compiler; }
        }
      });
      const goalHtml = hasQPS
        ? '<span class="dir-badge dir-up">qps &uarr;</span>' + (hasP99 ? ' <span class="dir-badge dir-down">p99 us &darr;</span>' : '')
        : (hasNS || hasUS ? '<span class="dir-badge dir-down">' + (hasNS && hasUS ? 'ns/us/op' : (hasUS ? 'us/op' : 'ns/op')) + ' &darr;</span>'
          : (hasMS ? '<span class="dir-badge dir-down">ms &darr;</span>' : '-'));
      html += '<tr><td><code>' + esc(sn) + '</code></td><td>' + goalHtml + '</td>';
      passRuns.forEach((r) => {
        const sr = (r.sub_results || []).find((x) => x.name === sn);
        let txt = "-";
        if (sr) {
          if (sr.extras && sr.extras.qps) txt = sr.extras.qps + " qps" + (sr.extras.p99_us ? " (p99=" + sr.extras.p99_us + "us)" : "");
          else if (sr.ns_per_op > 0) txt = sr.ns_per_op < 1000 ? sr.ns_per_op.toFixed(2) + " ns/op" : (sr.ns_per_op / 1000).toFixed(2) + " us/op";
          else if (sr.elapsed_ns > 0) txt = (sr.elapsed_ns / 1e6).toFixed(2) + " ms";
        }
        const cls = (passRuns.length > 1 && r.compiler === bestComp) ? 'num best-cell' : 'num';
        html += '<td class="' + cls + '">' + esc(txt) + '</td>';
      });
      html += '</tr>';
    });
    html += '</tbody></table></div>';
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
  function handleSortButton(btn) {
    const th = btn.closest("th");
    if (!th) return;
    const k = th.getAttribute("data-sort");
    if (state.sortKey === k) state.sortDir *= -1;
    else { state.sortKey = k; state.sortDir = 1; }
    renderTable(payload.report || { benchmarks: [], compilers: [], compiler_info: [] }, getMetaMap(payload.report || {}), filteredBenchmarks(payload.report || {}));
    const st = el("sortStatus");
    if (st) st.textContent = "Sorted by " + btn.textContent.trim() + ", " + (state.sortDir === 1 ? "ascending" : "descending");
  }
  const resultsTable = el("resultsTable");
  resultsTable.addEventListener("command", (ev) => {
    if (ev.command === "--sort" && ev.source) handleSortButton(ev.source);
  });
  if (!("commandForElement" in HTMLButtonElement.prototype)) {
    resultsTable.tHead.querySelectorAll('button[command="--sort"]').forEach((btn) => {
      btn.addEventListener("click", () => handleSortButton(btn));
    });
  }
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
