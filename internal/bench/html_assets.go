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
.section-title { margin: 0 0 10px; font-size: 16px; font-weight: 700; display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.legend-bar {
  display: flex; flex-wrap: wrap; gap: 10px 18px; align-items: center;
  margin-bottom: 16px; padding: 10px 14px; font-size: 12px; color: var(--muted);
  background: var(--surface); border: 1px solid var(--border); border-radius: 10px;
}
.dir-badge {
  display: inline-flex; align-items: center; gap: 3px;
  padding: 2px 8px; border-radius: 999px; font-size: 11px; font-weight: 700;
}
.dir-up { background: rgba(21,128,61,0.14); color: var(--pass); }
.dir-down { background: rgba(37,99,235,0.12); color: var(--accent); }
.chart-wrap { position: relative; overflow-x: auto; }
.tooltip {
  position: fixed; pointer-events: none; z-index: 99; display: none;
  background: var(--surface); color: var(--text); border: 1px solid var(--border);
  border-radius: 8px; padding: 8px 10px; font-size: 12px; box-shadow: 0 8px 20px rgba(0,0,0,0.2);
}
.two-col { display: grid; grid-template-columns: repeat(auto-fit, minmax(360px, 1fr)); gap: 16px; }
.table-scroll { overflow-x: auto; max-block-size: min(680px, 75vh); }
.table-scroll:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 6px; }
table { width: 100%; border-collapse: separate; border-spacing: 0; font-size: 13px; }
thead th { position: sticky; top: 0; background: var(--surface); z-index: 1; }
th, td { padding: 8px 10px; border-bottom: 1px solid var(--border); text-align: left; }
th { font-size: 12px; color: var(--muted); white-space: nowrap; }
th:has(> button) { padding: 0; }
th > button {
  all: unset; box-sizing: border-box; display: inline-flex; align-items: center; gap: 4px;
  width: 100%; min-height: 32px; padding: 8px 10px; cursor: pointer;
  font: inherit; font-weight: 700; color: inherit;
}
th.num > button { justify-content: flex-end; }
th > button:hover { color: var(--accent); }
th > button:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; border-radius: 4px; }
th[aria-sort="ascending"] > button::after { content: " \25B2"; font-size: 10px; }
th[aria-sort="descending"] > button::after { content: " \25BC"; font-size: 10px; }
tr.clickable:hover { background: var(--surface-alt); cursor: pointer; }
.num { text-align: right; font-variant-numeric: tabular-nums; white-space: nowrap; }
.best-cell { font-weight: 700; color: var(--pass); }
.sr-only {
  position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px;
  overflow: hidden; clip-path: inset(50%); white-space: nowrap; border: 0;
}
.badge {
  display: inline-block; padding: 2px 7px; border-radius: 999px;
  font-size: 11px; font-weight: 700;
}
.badge-pass { background: rgba(21,128,61,0.14); color: var(--pass); }
.badge-fail { background: rgba(185,28,28,0.14); color: var(--fail); }
.badge-unavail { background: rgba(100,116,139,0.16); color: var(--muted); }
.dot { display: inline-block; width: 9px; height: 9px; border-radius: 50%; margin-right: 6px; vertical-align: middle; }
.cmp-row { display: flex; align-items: center; gap: 10px; padding: 5px 0; border-bottom: 1px solid var(--border); font-size: 13px; }
.cmp-name { width: 138px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.cmp-bar-bg { flex: 1; height: 14px; background: var(--surface-alt); border-radius: 4px; overflow: hidden; position: relative; }
.cmp-bar-fill { height: 100%; border-radius: 4px; }
.cmp-val { min-width: 155px; text-align: right; font-variant-numeric: tabular-nums; font-weight: 600; font-size: 12px; white-space: nowrap; }
.cmp-times { font-weight: 400; color: var(--muted); margin-left: 4px; }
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

  <section class="legend-bar" aria-label="Metrics and Units Guide">
    <span><span class="dir-badge dir-up">&uarr; Higher is better</span> Speedup vs Go (<code>x</code>, 1.00x = Go), HTTP Throughput (<code>qps</code> = req/s)</span>
    <span><span class="dir-badge dir-down">&darr; Lower is better</span> Time (<code>ms</code>, <code>ns/op</code>, <code>us/op</code>), Jitter (<code>IQR ms</code>), Build (<code>cold / warm ms</code>), Size (<code>KiB</code>/<code>MiB</code>), Peak RSS (<code>KiB</code>/<code>MiB</code>), Tail Latency (<code>p99 us</code>)</span>
  </section>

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
        <option value="speedup">Speedup vs Go (x, &uarr; higher is better)</option>
        <option value="median_ms">Median Time (ms, &darr; lower is better)</option>
        <option value="cold_build_ms">Cold Build Time (ms, &darr; lower is better)</option>
        <option value="warm_build_ms">Warm Cached Build Time (ms, &darr; lower is better)</option>
        <option value="stripped_kib">Stripped Binary Size (KiB/MiB, &darr; lower is better)</option>
        <option value="rss_kib">Peak RSS Memory (KiB/MiB, &darr; lower is better)</option>
        <option value="wasm_raw_kib">Wasm32 Raw Size (KiB/MiB, &darr; lower is better)</option>
        <option value="wasm_gz_kib">Wasm32 Gzip-9 Size (KiB/MiB, &darr; lower is better)</option>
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
      <h2 class="section-title">Side-by-Side 2-Compiler Comparator <span class="dir-badge dir-up">&gt; 1.00x = A faster &uarr;</span></h2>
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
      <div id="inspectorBox" class="inspector-empty">Click any row in the results table below to inspect sub-benchmarks, units, directions (ns/op &darr;, qps &uarr; / p99 us &darr;), and checksums.</div>
    </div>
  </section>

  <section class="card">
    <h2 class="section-title" id="resultsHeading">Benchmark Results Table (Click Headers to Sort, Row to Inspect)</h2>
    <div id="sortStatus" class="sr-only" role="status"></div>
    <div class="table-scroll" role="region" tabindex="0" aria-labelledby="resultsHeading">
      <table id="resultsTable">
        <thead>
          <tr>
            <th scope="col" data-sort="dimension" data-type="text"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Dimension</button></th>
            <th scope="col" data-sort="id" data-type="text"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Benchmark</button></th>
            <th scope="col" data-sort="compiler" data-type="text"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Compiler</button></th>
            <th scope="col" data-sort="family" data-type="text"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Family</button></th>
            <th scope="col" data-sort="status" data-type="text"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Status</button></th>
            <th scope="col" data-sort="speedup" data-type="number" class="num" title="Speedup relative to Go gc (higher is better)"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Speedup vs Go (x &uarr;)</button></th>
            <th scope="col" data-sort="median_ms" data-type="number" class="num" title="Median execution time in milliseconds (lower is better)"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Median (ms &darr;)</button></th>
            <th scope="col" data-sort="iqr_ms" data-type="number" class="num" title="Interquartile range jitter in milliseconds (lower is better)"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">IQR (ms &darr;)</button></th>
            <th scope="col" data-sort="build_ms" data-type="number" class="num" title="Cold / warm cached build time in milliseconds (lower is better; sorted by cold)"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Build Cold/Warm (ms &darr;)</button></th>
            <th scope="col" data-sort="size_kib" data-type="number" class="num" title="Stripped native binary or Wasm32 artifact size (lower is better)"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Artifact Size (&darr;)</button></th>
            <th scope="col" data-sort="rss_kib" data-type="number" class="num" title="Peak resident set memory size in KiB/MiB (lower is better)"><button type="button" commandfor="resultsTable" command="--sort" aria-description="Sortable">Peak RSS (&darr;)</button></th>
            <th scope="col">Checksum</th>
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
