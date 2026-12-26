package bench

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// GenerateCharts renders the full set of comparison SVG charts into outDir
// and returns the list of generated filenames.
func GenerateCharts(rep *SuiteReport, outDir string) ([]string, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir charts dir %s: %w", outDir, err)
	}
	files := []struct {
		name string
		svg  string
	}{
		{name: "overview_speedup.svg", svg: RenderOverviewSpeedupSVG(rep)},
		{name: "go_compilers_matrix.svg", svg: RenderGoCompilersMatrixSVG(rep)},
		{name: "concurrency_compare.svg", svg: RenderConcurrencyCompareSVG(rep)},
		{name: "footprint_build_size.svg", svg: RenderFootprintSVG(rep)},
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		full := filepath.Join(outDir, f.name)
		if err := os.WriteFile(full, []byte(f.svg), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", full, err)
		}
		names = append(names, f.name)
	}
	return names, nil
}

type chartGroup struct {
	label string
	items []chartBar
}

type chartBar struct {
	compiler string
	label    string
	color    string
	value    float64
	note     string
	failed   bool
}

// RenderOverviewSpeedupSVG renders a grouped horizontal bar chart of geometric-mean
// speedup vs Go across overall and every benchmark dimension.
func RenderOverviewSpeedupSVG(rep *SuiteReport) string {
	meta := buildCompilerMetaMap(rep)
	passingComps := orderedPassingCompilers(rep, "")
	dims := orderedDimensions(rep)

	var groups []chartGroup
	if len(passingComps) > 0 {
		overall := chartGroup{label: "Overall (Geomean)"}
		for _, comp := range passingComps {
			if gm := compilerGeomeanSpeedup(rep, comp, ""); gm > 0 {
				m := meta[comp]
				overall.items = append(overall.items, chartBar{
					compiler: comp,
					label:    m.DisplayName,
					color:    m.ColorHex,
					value:    gm,
					note:     fmt.Sprintf("%.2fx", gm),
				})
			}
		}
		if len(overall.items) > 0 {
			groups = append(groups, overall)
		}
		for _, dim := range dims {
			g := chartGroup{label: dimensionTitle(dim)}
			for _, comp := range passingComps {
				if gm := compilerGeomeanSpeedup(rep, comp, dim); gm > 0 {
					m := meta[comp]
					g.items = append(g.items, chartBar{
						compiler: comp,
						label:    m.DisplayName,
						color:    m.ColorHex,
						value:    gm,
						note:     fmt.Sprintf("%.2fx", gm),
					})
				}
			}
			if len(g.items) > 0 {
				groups = append(groups, g)
			}
		}
	}

	sub := fmt.Sprintf("Geometric-mean speedup vs Go (higher is better \u2191, 1.00x = Go baseline) | %s/%s | runs=%d",
		rep.GOOS, rep.GOARCH, rep.Runs)
	if rep.HostCPU != "" {
		sub = fmt.Sprintf("Geometric-mean speedup vs Go (higher is better \u2191, 1.00x = Go baseline) | %s (%s/%s, runs=%d)",
			rep.HostCPU, rep.GOOS, rep.GOARCH, rep.Runs)
	}
	return renderGroupedBarSVG("Overview: Speedup vs Go by Dimension", sub, groups, passingComps, meta, 1.0, "x", "Speedup vs Go (x, higher is better \u2191)")
}

// RenderGoCompilersMatrixSVG renders a head-to-head Go compiler comparison across every benchmark.
func RenderGoCompilersMatrixSVG(rep *SuiteReport) string {
	meta := buildCompilerMetaMap(rep)
	goComps := orderedActiveCompilersByFamily(rep, "go")
	var groups []chartGroup

	for _, b := range rep.Benchmarks {
		g := chartGroup{label: b.ID}
		byComp := indexRunsByCompiler(b)
		refMS := bestGoBaselineMS(b)
		for _, comp := range goComps {
			r, ok := byComp[comp]
			if !ok || r.Status == "SKIP" || r.Status == "UNAVAILABLE" {
				continue
			}
			m := meta[comp]
			if r.Status != "PASS" {
				g.items = append(g.items, chartBar{
					compiler: comp,
					label:    m.DisplayName,
					color:    m.ColorHex,
					value:    0,
					note:     r.Status,
					failed:   true,
				})
				continue
			}
			val := r.SpeedupVsGo
			if val <= 0 && refMS > 0 && r.MedianMS > 0 {
				val = refMS / r.MedianMS
			}
			if val <= 0 {
				val = 1.0
			}
			note := fmt.Sprintf("%.2fx (%.1f ms)", val, r.MedianMS)
			g.items = append(g.items, chartBar{
				compiler: comp,
				label:    m.DisplayName,
				color:    m.ColorHex,
				value:    val,
				note:     note,
			})
		}
		if len(g.items) > 0 {
			groups = append(groups, g)
		}
	}

	sub := fmt.Sprintf("Speedup vs Go gc (higher is better \u2191; parenthesized median ms = lower is better \u2193) | %s/%s", rep.GOOS, rep.GOARCH)
	return renderGroupedBarSVG("Go Compilers Matrix: LLGo vs Go vs Marmot vs TinyGo", sub, groups, goComps, meta, 1.0, "x", "Speedup vs Go (x, higher is better \u2191)")
}

// RenderConcurrencyCompareSVG spotlights concurrency and network benchmarks across all languages.
func RenderConcurrencyCompareSVG(rep *SuiteReport) string {
	meta := buildCompilerMetaMap(rep)
	var concComps []string
	seen := make(map[string]bool)
	var groups []chartGroup

	for _, b := range rep.Benchmarks {
		if b.Dimension != "concurrency" {
			continue
		}
		g := chartGroup{label: b.ID}
		refMS := bestGoBaselineMS(b)
		for _, r := range b.Compilers {
			if r.Status != "PASS" {
				continue
			}
			if !seen[r.Compiler] {
				seen[r.Compiler] = true
				concComps = append(concComps, r.Compiler)
			}
			m := meta[r.Compiler]
			val := r.SpeedupVsGo
			if val <= 0 && refMS > 0 && r.MedianMS > 0 {
				val = refMS / r.MedianMS
			}
			if val <= 0 {
				val = 1.0
			}
			g.items = append(g.items, chartBar{
				compiler: r.Compiler,
				label:    m.DisplayName,
				color:    m.ColorHex,
				value:    val,
				note:     fmt.Sprintf("%.2fx (%.1f ms)", val, r.MedianMS),
			})
		}
		if len(g.items) > 0 {
			groups = append(groups, g)
		}
	}

	sub := fmt.Sprintf("Concurrency & networking speedup vs Go (higher is better \u2191; parenthesized ms = lower is better \u2193) | %s/%s", rep.GOOS, rep.GOARCH)
	return renderGroupedBarSVG("Concurrency & Network Comparison", sub, groups, concComps, meta, 1.0, "x", "Speedup vs Go (x, higher is better \u2191)")
}

// RenderFootprintSVG renders a side-by-side footprint chart comparing median stripped binary size,
// median cold/warm build time, and Wasm32 raw/gzip sizes when present.
func RenderFootprintSVG(rep *SuiteReport) string {
	meta := buildCompilerMetaMap(rep)
	comps := orderedPassingCompilers(rep, "")

	type fpRow struct {
		comp       string
		name       string
		color      string
		sizeKiB    float64
		buildMS    float64
		warmMS     float64
		wasmRawKiB float64
		wasmGzKiB  float64
	}
	var rows []fpRow
	hasWasm := false
	for _, comp := range comps {
		var sizes, builds, warms, wRaw, wGz []float64
		for _, b := range rep.Benchmarks {
			for _, r := range b.Compilers {
				if r.Compiler != comp || r.Status != "PASS" {
					continue
				}
				if b.Wasm {
					if r.WasmBytes > 0 {
						wRaw = append(wRaw, float64(r.WasmBytes)/1024.0)
						hasWasm = true
					}
					if r.WasmGzipBytes > 0 {
						wGz = append(wGz, float64(r.WasmGzipBytes)/1024.0)
					}
				} else if r.StrippedBytes > 0 {
					sizes = append(sizes, float64(r.StrippedBytes)/1024.0)
				}
				cold := r.ColdBuildMS
				if cold <= 0 {
					cold = r.BuildMS
				}
				if cold > 0 {
					builds = append(builds, cold)
				}
				if r.WarmBuildMS > 0 {
					warms = append(warms, r.WarmBuildMS)
				}
			}
		}
		m := meta[comp]
		row := fpRow{comp: comp, name: m.DisplayName, color: m.ColorHex}
		if len(sizes) > 0 {
			row.sizeKiB, _, _, _ = summarizeFloats(sizes)
		}
		if len(builds) > 0 {
			row.buildMS, _, _, _ = summarizeFloats(builds)
		}
		if len(warms) > 0 {
			row.warmMS, _, _, _ = summarizeFloats(warms)
		}
		if len(wRaw) > 0 {
			row.wasmRawKiB, _, _, _ = summarizeFloats(wRaw)
		}
		if len(wGz) > 0 {
			row.wasmGzKiB, _, _, _ = summarizeFloats(wGz)
		}
		if row.sizeKiB > 0 || row.buildMS > 0 || row.wasmRawKiB > 0 {
			rows = append(rows, row)
		}
	}

	if len(rows) == 0 {
		return renderEmptySVG("Footprint: Binary Size, Build Time & Wasm", "No passing compiler footprint metrics available.")
	}

	hasWarm := false
	for _, r := range rows {
		if r.warmMS > 0 {
			hasWarm = true
			break
		}
	}

	width := 980
	panelCount := 2
	if hasWasm {
		panelCount = 3
		width = 1180
	}
	rowH := 30
	headerH := 86
	footerH := 38
	height := headerH + len(rows)*rowH + footerH + 16

	var sb strings.Builder
	writeSVGHeader(&sb, width, height, "Footprint: Stripped Binary Size, Build Time & Wasm32",
		fmt.Sprintf("Median footprint across passing benchmarks (shorter bar / lower is better \u2193) | %s/%s", rep.GOOS, rep.GOARCH))

	labelW := 155
	gap := 24
	usableW := width - labelW - 36 - gap*(panelCount-1)
	panelW := usableW / panelCount

	maxSize := 1.0
	maxBuild := 1.0
	maxWasm := 1.0
	for _, r := range rows {
		if r.sizeKiB > maxSize {
			maxSize = r.sizeKiB
		}
		if r.buildMS > maxBuild {
			maxBuild = r.buildMS
		}
		if r.wasmRawKiB > maxWasm {
			maxWasm = r.wasmRawKiB
		}
	}

	// Panel headers
	p0X := labelW
	p1X := p0X + panelW + gap
	p2X := p1X + panelW + gap
	buildHeader := "Median Cold Build (ms \u2193)"
	if hasWarm {
		buildHeader = "Build: Cold / Warm (ms \u2193)"
	}
	sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="sec-title">Stripped Binary (KiB/MiB &#8595;)</text>`, p0X, headerH-12))
	sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="sec-title">%s</text>`, p1X, headerH-12, xmlEscape(buildHeader)))
	if hasWasm {
		sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="sec-title">Wasm32: Raw / Gzip-9 (KiB &#8595;)</text>`, p2X, headerH-12))
	}

	barMaxW := float64(panelW - 108)
	if barMaxW < 60 {
		barMaxW = 60
	}

	for i, r := range rows {
		y := headerH + i*rowH
		if i%2 == 0 {
			sb.WriteString(fmt.Sprintf(`<rect x="16" y="%d" width="%d" height="%d" rx="4" class="zebra"/>`, y-3, width-32, rowH-2))
		}
		sb.WriteString(fmt.Sprintf(`<circle cx="28" cy="%d" r="5" fill="%s"/>`, y+10, r.color))
		sb.WriteString(fmt.Sprintf(`<text x="40" y="%d" class="row-label">%s</text>`, y+14, xmlEscape(r.name)))

		// Panel 0: Binary size
		if r.sizeKiB > 0 {
			bw := math.Max(4, (r.sizeKiB/maxSize)*barMaxW)
			sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%.1f" height="16" rx="3" fill="%s" opacity="0.9"/>`, p0X, y+2, bw, r.color))
			sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" class="val-label">%s</text>`, float64(p0X)+bw+6, y+14, formatKiB(r.sizeKiB)))
		} else {
			sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="muted-label">n/a</text>`, p0X, y+14))
		}

		// Panel 1: Build time
		if r.buildMS > 0 {
			bw := math.Max(4, (r.buildMS/maxBuild)*barMaxW)
			sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%.1f" height="16" rx="3" fill="%s" opacity="0.75"/>`, p1X, y+2, bw, r.color))
			lbl := fmt.Sprintf("%.0f ms", r.buildMS)
			if r.warmMS > 0 {
				lbl = fmt.Sprintf("%.0f / %.0f ms", r.buildMS, r.warmMS)
			}
			sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" class="val-label">%s</text>`, float64(p1X)+bw+6, y+14, lbl))
		} else {
			sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="muted-label">n/a</text>`, p1X, y+14))
		}

		// Panel 2: Wasm raw + gzip overlay
		if hasWasm {
			if r.wasmRawKiB > 0 {
				bwRaw := math.Max(4, (r.wasmRawKiB/maxWasm)*barMaxW)
				bwGz := math.Max(3, (r.wasmGzKiB/maxWasm)*barMaxW)
				sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%.1f" height="16" rx="3" fill="%s" opacity="0.32"/>`, p2X, y+2, bwRaw, r.color))
				sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%.1f" height="16" rx="3" fill="%s" opacity="0.95"/>`, p2X, y+2, bwGz, r.color))
				sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" class="val-label">%.0f / %.0f KiB</text>`,
					float64(p2X)+bwRaw+6, y+14, r.wasmRawKiB, r.wasmGzKiB))
			} else {
				sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="muted-label">n/a</text>`, p2X, y+14))
			}
		}
	}

	footNote := "All panels: shorter bar = lower is better \u2193."
	if hasWarm {
		footNote += " Build bar shows cold build; label shows cold / warm cached ms."
	}
	if hasWasm {
		footNote += " Wasm: light bar = raw, dark bar = gzip-9."
	}
	sb.WriteString(fmt.Sprintf(`<text x="24" y="%d" class="axis-label">%s</text>`, height-14, xmlEscape(footNote)))
	sb.WriteString("</svg>\n")
	return sb.String()
}

func renderGroupedBarSVG(
	title string,
	subtitle string,
	groups []chartGroup,
	legendComps []string,
	meta map[string]CompilerStatus,
	refLine float64,
	unit string,
	axisCaption string,
) string {
	if len(groups) == 0 {
		return renderEmptySVG(title, "No benchmark data available for this view.")
	}

	width := 980
	labelW := 180
	rightPad := 125
	plotX := labelW
	plotW := width - labelW - rightPad
	barH := 18
	barGap := 4
	groupGap := 18

	legendRows := 1
	if len(legendComps) > 6 {
		legendRows = (len(legendComps) + 5) / 6
	}
	headerH := 82 + legendRows*22
	bodyH := 0
	maxVal := refLine
	for _, g := range groups {
		bodyH += len(g.items)*(barH+barGap) + groupGap
		for _, it := range g.items {
			if it.value > maxVal {
				maxVal = it.value
			}
		}
	}
	if maxVal <= 0 {
		maxVal = 1.0
	}
	maxVal = niceAxisMax(maxVal)
	footerH := 50
	height := headerH + bodyH + footerH

	var sb strings.Builder
	writeSVGHeader(&sb, width, height, title, subtitle)

	// Legend
	for i, comp := range legendComps {
		col := i % 6
		row := i / 6
		lx := 24 + col*156
		ly := 64 + row*20
		m := meta[comp]
		sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="11" height="11" rx="2" fill="%s"/>`, lx, ly-9, m.ColorHex))
		sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="legend-text">%s</text>`, lx+16, ly, xmlEscape(m.DisplayName)))
	}

	// Gridlines & axis ticks
	ticks := 4
	plotTop := headerH - 4
	plotBottom := headerH + bodyH - groupGap/2
	for t := 0; t <= ticks; t++ {
		val := maxVal * float64(t) / float64(ticks)
		gx := float64(plotX) + (val/maxVal)*float64(plotW)
		sb.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" class="grid"/>`, gx, plotTop, gx, plotBottom))
		sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" text-anchor="middle" class="axis-label">%.2g%s</text>`, gx, plotBottom+16, val, unit))
	}
	if axisCaption != "" {
		sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" text-anchor="middle" class="axis-label">%s</text>`,
			float64(plotX)+float64(plotW)/2.0, plotBottom+34, xmlEscape(axisCaption)))
	}

	// Reference baseline line (e.g. 1.00x = Go)
	if refLine > 0 && refLine <= maxVal {
		rx := float64(plotX) + (refLine/maxVal)*float64(plotW)
		sb.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" class="refline"/>`, rx, plotTop, rx, plotBottom))
		sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" text-anchor="middle" class="axis-label">1.00x Go</text>`, rx, plotTop-4))
	}

	curY := headerH
	for gi, g := range groups {
		gh := len(g.items)*(barH+barGap) - barGap
		if gi%2 == 0 {
			sb.WriteString(fmt.Sprintf(`<rect x="14" y="%d" width="%d" height="%d" rx="6" class="zebra"/>`, curY-5, width-28, gh+10))
		}
		midY := curY + gh/2 + 4
		sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="end" class="group-label">%s</text>`, labelW-14, midY, xmlEscape(truncate(g.label, 24))))

		for bi, it := range g.items {
			by := curY + bi*(barH+barGap)
			if it.failed {
				sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="18" height="%d" rx="3" fill="none" stroke="%s" stroke-dasharray="3,2"/>`, plotX, by, barH, it.color))
				sb.WriteString(fmt.Sprintf(`<text x="%d" y="%d" class="fail-label">%s: %s</text>`, plotX+24, by+13, xmlEscape(it.compiler), xmlEscape(it.note)))
				continue
			}
			bw := math.Max(3, (it.value/maxVal)*float64(plotW))
			sb.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="%.1f" height="%d" rx="3" fill="%s"/>`, plotX, by, bw, barH, it.color))
			sb.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" class="val-label">%s</text>`, float64(plotX)+bw+7, by+13, xmlEscape(it.note)))
		}
		curY += gh + groupGap
	}

	sb.WriteString("</svg>\n")
	return sb.String()
}

func renderEmptySVG(title, msg string) string {
	var sb strings.Builder
	writeSVGHeader(&sb, 760, 140, title, msg)
	sb.WriteString(`<text x="24" y="102" class="muted-label">Run benchrun with matching benchmarks to populate this chart.</text>`)
	sb.WriteString("</svg>\n")
	return sb.String()
}

func writeSVGHeader(sb *strings.Builder, width, height int, title, subtitle string) {
	sb.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`,
		width, height, width, height, xmlEscape(title)))
	sb.WriteString(`<style>
  svg { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif; }
  .bg { fill: #ffffff; stroke: #e2e8f0; stroke-width: 1; }
  .zebra { fill: #f8fafc; }
  .title { fill: #0f172a; font-size: 17px; font-weight: 700; }
  .subtitle { fill: #475569; font-size: 12px; }
  .sec-title { fill: #334155; font-size: 12px; font-weight: 700; }
  .group-label { fill: #0f172a; font-size: 12px; font-weight: 600; }
  .row-label { fill: #0f172a; font-size: 12px; font-weight: 600; }
  .legend-text { fill: #334155; font-size: 11px; font-weight: 500; }
  .val-label { fill: #1e293b; font-size: 11px; font-weight: 600; }
  .muted-label { fill: #64748b; font-size: 11px; }
  .fail-label { fill: #b91c1c; font-size: 11px; font-weight: 600; }
  .axis-label { fill: #64748b; font-size: 11px; }
  .grid { stroke: #e2e8f0; stroke-width: 1; }
  .refline { stroke: #0f172a; stroke-width: 1.4; stroke-dasharray: 4,3; opacity: 0.55; }
  @media (prefers-color-scheme: dark) {
    .bg { fill: #0d1117; stroke: #30363d; }
    .zebra { fill: #161b22; }
    .title { fill: #f0f6fc; }
    .subtitle { fill: #8b949e; }
    .sec-title { fill: #c9d1d9; }
    .group-label { fill: #f0f6fc; }
    .row-label { fill: #f0f6fc; }
    .legend-text { fill: #c9d1d9; }
    .val-label { fill: #e6edf3; }
    .muted-label { fill: #8b949e; }
    .fail-label { fill: #f85149; }
    .axis-label { fill: #8b949e; }
    .grid { stroke: #21262d; }
    .refline { stroke: #e6edf3; opacity: 0.45; }
  }
</style>`)
	sb.WriteString(fmt.Sprintf(`<rect x="0.5" y="0.5" width="%d" height="%d" rx="10" class="bg"/>`, width-1, height-1))
	sb.WriteString(fmt.Sprintf(`<text x="24" y="30" class="title">%s</text>`, xmlEscape(title)))
	sb.WriteString(fmt.Sprintf(`<text x="24" y="48" class="subtitle">%s</text>`, xmlEscape(subtitle)))
}
