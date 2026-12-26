package bench

import (
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/xgo-dev/llgo-leaderboards/internal/isa"
)

// ScorecardOptions controls rendering of results/SCORECARD.md.
type ScorecardOptions struct {
	ChartsRelDir string
	ISAAudit     *isa.AuditReport
}

// RenderScorecard generates a rich GitHub-flavored Markdown scorecard with embedded
// SVG charts, Mermaid xychart-beta headlines, competitor matrix, per-dimension tables
// with visual bars, collapsible sub-benchmark details, and optional ISA audit results.
func RenderScorecard(rep *SuiteReport, opts ScorecardOptions) string {
	if strings.TrimSpace(opts.ChartsRelDir) == "" {
		opts.ChartsRelDir = "charts"
	}
	meta := buildCompilerMetaMap(rep)

	verifiedBench, totalBench, mismatchCount := countParityStats(rep)
	parityBadge := fmt.Sprintf("PASS (%d/%d benchmarks bit-identical, 0 mismatches)", verifiedBench, totalBench)
	if mismatchCount > 0 {
		parityBadge = fmt.Sprintf("WARN (%d checksum mismatch(es) across %d benchmarks)", mismatchCount, totalBench)
	}

	var sb strings.Builder
	sb.WriteString("# LLGo Multi-Compiler Benchmark Scorecard\n\n")
	sb.WriteString("| Field | Value |\n")
	sb.WriteString("|---|---|\n")
	sb.WriteString(fmt.Sprintf("| **Timestamp (UTC)** | `%s` |\n", rep.Timestamp))
	sb.WriteString(fmt.Sprintf("| **Platform** | `%s/%s` |\n", rep.GOOS, rep.GOARCH))
	if rep.HostCPU != "" {
		sb.WriteString(fmt.Sprintf("| **Host CPU** | %s |\n", rep.HostCPU))
	}
	sb.WriteString(fmt.Sprintf("| **Methodology** | Interleaved alternating runs=`%d`, warmup=`%d`, quick=`%v` |\n", rep.Runs, rep.Warmup, rep.Quick))
	sb.WriteString(fmt.Sprintf("| **Zero-Hack Checksum Parity** | **%s** |\n\n", parityBadge))

	sb.WriteString("> **Metrics & Units Guide**: **\u2191 Higher is better** for `Speedup vs Go (x)`, `Relative Speed`, and HTTP throughput (`qps` = requests/sec). **\u2193 Lower is better** for `Median Time (ms)`, `IQR Jitter (ms)`, `Build Cold / Warm (ms)` (`cold / warm` cached rebuild), `Stripped / Wasm Size (KiB/MiB)`, `Peak RSS (KiB/MiB)`, per-op latency (`ns/op`, `us/op`), and HTTP tail latency (`p99 us`).\n\n")

	// Embedded SVG visual charts.
	sb.WriteString("## Visual Overview\n\n")
	sb.WriteString(fmt.Sprintf("![Overview Speedup vs Go](%s)\n\n", path.Join(opts.ChartsRelDir, "overview_speedup.svg")))
	sb.WriteString(fmt.Sprintf("![Go Compilers Matrix](%s)\n\n", path.Join(opts.ChartsRelDir, "go_compilers_matrix.svg")))
	sb.WriteString(fmt.Sprintf("![Concurrency & Network Comparison](%s)\n\n", path.Join(opts.ChartsRelDir, "concurrency_compare.svg")))
	sb.WriteString(fmt.Sprintf("![Footprint: Binary Size, Build Time & Wasm](%s)\n\n", path.Join(opts.ChartsRelDir, "footprint_build_size.svg")))

	// GitHub-native Mermaid xychart-beta headline charts.
	writeMermaidHeadline(&sb, rep, meta)

	// Competitor Matrix Table.
	hasWarmOverall := reportHasWarmBuilds(rep)
	sb.WriteString("## Competitor Toolchain Matrix\n\n")
	if hasWarmOverall {
		sb.WriteString("| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go (x \u2191) | Median Build Cold / Warm (ms \u2193) | Median Stripped Size (\u2193) | Wasm |\n")
	} else {
		sb.WriteString("| Compiler | Family | Language | Status / Version | Passed | Geomean vs Go (x \u2191) | Median Cold Build (ms \u2193) | Median Stripped Size (\u2193) | Wasm |\n")
	}
	sb.WriteString("|---|---|---|---|---:|---:|---:|---:|---|\n")

	inventory := rep.CompilerInfo
	if len(inventory) == 0 {
		for _, id := range rep.Compilers {
			inventory = append(inventory, meta[id])
		}
	}
	for _, ci := range inventory {
		passCnt, attCnt, gm, medBuild, medWarm, medSize := summarizeCompilerOverall(rep, ci.ID)
		verCell := fmt.Sprintf("`%s`", truncate(ci.Version, 56))
		if !ci.Available {
			verCell = "**UNAVAILABLE**"
			if ci.InstallRecipe != "" {
				verCell += fmt.Sprintf(" (%s)", truncate(ci.InstallRecipe, 48))
			}
		}
		passCell := "-"
		if attCnt > 0 {
			passCell = fmt.Sprintf("%d/%d", passCnt, attCnt)
		}
		gmCell := "-"
		if gm > 0 {
			gmCell = fmt.Sprintf("**%.2fx**", gm)
		}
		buildCell := "-"
		if medBuild > 0 {
			if hasWarmOverall && medWarm > 0 {
				buildCell = fmt.Sprintf("%.0f / %.0f ms", medBuild, medWarm)
			} else {
				buildCell = fmt.Sprintf("%.0f ms", medBuild)
			}
		}
		sizeCell := "-"
		if medSize > 0 {
			sizeCell = formatKiB(medSize)
		}
		wasmCell := "no"
		if ci.WasmSupported {
			wasmCell = "yes"
		}
		sb.WriteString(fmt.Sprintf("| **%s** (`%s`) | `%s` | %s | %s | %s | %s | %s | %s | %s |\n",
			ci.DisplayName, ci.ID, ci.Family, ci.Language, verCell, passCell, gmCell, buildCell, sizeCell, wasmCell))
	}
	sb.WriteString("\n")

	// Per-dimension rich tables.
	dims := orderedDimensions(rep)
	for _, dim := range dims {
		sb.WriteString(fmt.Sprintf("## Dimension: %s\n\n", dimensionTitle(dim)))
		dimHasWasm := false
		dimHasWarm := false
		for _, b := range rep.Benchmarks {
			if b.Dimension != dim {
				continue
			}
			if b.Wasm {
				dimHasWasm = true
			}
			for _, r := range b.Compilers {
				if r.WarmBuildMS > 0 {
					dimHasWarm = true
				}
			}
		}
		buildCol := "Cold Build (ms \u2193)"
		if dimHasWarm {
			buildCol = "Build Cold / Warm (ms \u2193)"
		}
		if dimHasWasm {
			sb.WriteString(fmt.Sprintf("| Benchmark | Compiler | Status | Relative Speed (\u2191) | Speedup vs Go (x \u2191) | Median Time (ms \u2193) | IQR (ms \u2193) | %s | Wasm Raw (\u2193) | Wasm Gzip (-9) (\u2193) | Checksum |\n", buildCol))
			sb.WriteString("|---|---|---|---|---:|---:|---:|---:|---:|---:|---|\n")
		} else {
			sb.WriteString(fmt.Sprintf("| Benchmark | Compiler | Status | Relative Speed (\u2191) | Speedup vs Go (x \u2191) | Median Time (ms \u2193) | IQR (ms \u2193) | %s | Stripped Size (\u2193) | Peak RSS (\u2193) | Checksum |\n", buildCol))
			sb.WriteString("|---|---|---|---|---:|---:|---:|---:|---:|---:|---|\n")
		}

		for _, b := range rep.Benchmarks {
			if b.Dimension != dim {
				continue
			}
			maxSpeedup := maxBenchmarkSpeedup(b)
			for _, r := range b.Compilers {
				if r.Status == "SKIP" {
					continue
				}
				if r.Status != "PASS" {
					buildFailStr := "-"
					if r.BuildMS > 0 {
						buildFailStr = fmt.Sprintf("%.0f ms", r.BuildMS)
					}
					sb.WriteString(fmt.Sprintf("| `%s` | `%s` | **%s** | - | - | - | - | %s | - | - | %s |\n",
						b.ID, r.Compiler, r.Status, buildFailStr, truncate(r.Error, 44)))
					continue
				}
				bar := renderUnicodeBar(r.SpeedupVsGo, maxSpeedup, 10)
				badge := formatSpeedupBadge(r.Compiler, r.SpeedupVsGo)
				buildStr := fmt.Sprintf("%.0f ms", r.BuildMS)
				if r.WarmBuildMS > 0 {
					buildStr = fmt.Sprintf("%.0f / %.0f ms", r.BuildMS, r.WarmBuildMS)
				}
				if dimHasWasm {
					sb.WriteString(fmt.Sprintf("| `%s` | `%s` | PASS | `%s` | %s | %.2f ms | %.2f ms | %s | %s | %s | `%s` |\n",
						b.ID, r.Compiler, bar, badge, r.MedianMS, r.IQRMS, buildStr,
						formatKiB(float64(r.WasmBytes)/1024.0), formatKiB(float64(r.WasmGzipBytes)/1024.0),
						truncate(r.Checksum, 16)))
				} else {
					sb.WriteString(fmt.Sprintf("| `%s` | `%s` | PASS | `%s` | %s | %.2f ms | %.2f ms | %s | %s | %s | `%s` |\n",
						b.ID, r.Compiler, bar, badge, r.MedianMS, r.IQRMS, buildStr,
						formatKiB(float64(r.StrippedBytes)/1024.0), formatKiB(float64(r.MaxRSSKB)),
						truncate(r.Checksum, 16)))
				}
			}
		}
		sb.WriteString("\n")

		// Collapsible sub-benchmark breakdowns for this dimension.
		for _, b := range rep.Benchmarks {
			if b.Dimension != dim {
				continue
			}
			subNames := collectSubNames(b)
			if len(subNames) == 0 {
				continue
			}
			sb.WriteString(fmt.Sprintf("<details>\n<summary>Sub-benchmark breakdown: <code>%s</code> (%s)</summary>\n\n", b.ID, b.Title))
			sb.WriteString("| Subcase | Unit / Goal |")
			var passComps []CompilerRun
			for _, c := range b.Compilers {
				if c.Status == "PASS" {
					passComps = append(passComps, c)
					sb.WriteString(fmt.Sprintf(" `%s` |", c.Compiler))
				}
			}
			sb.WriteString("\n|---|---|")
			for range passComps {
				sb.WriteString("---:|")
			}
			sb.WriteString("\n")
			for _, subName := range subNames {
				goal := inferSubcaseGoal(passComps, subName)
				bestComp := bestSubcaseCompiler(passComps, subName)
				sb.WriteString(fmt.Sprintf("| `%s` | %s |", subName, goal))
				for _, c := range passComps {
					cell := "-"
					for _, sr := range c.SubResults {
						if sr.Name == subName {
							cell = formatSubCell(sr)
							if c.Compiler == bestComp && len(passComps) > 1 {
								cell = "**" + cell + "**"
							}
							break
						}
					}
					sb.WriteString(fmt.Sprintf(" %s |", cell))
				}
				sb.WriteString("\n")
			}
			sb.WriteString("\n</details>\n\n")
		}
	}

	// Optional ISA Audit Table.
	if opts.ISAAudit != nil && len(opts.ISAAudit.Results) > 0 {
		sb.WriteString(isa.RenderMarkdown(opts.ISAAudit))
		sb.WriteString("\n")
	} else {
		sb.WriteString("## Hardware ISA Audit\n\n")
		sb.WriteString("_Run `go run ./cmd/isa-audit --bin-dir=.bench-bins --json-out=results/isa-audit.json` and pass `--isa-audit=results/isa-audit.json` to `benchrun` to embed the disassembly verification matrix here._\n")
	}

	return sb.String()
}

func writeMermaidHeadline(sb *strings.Builder, rep *SuiteReport, meta map[string]CompilerStatus) {
	comps := orderedPassingCompilers(rep, "")
	var labels []string
	var speedups []float64
	var sizeLabels []string
	var sizes []float64

	for _, comp := range comps {
		if gm := compilerGeomeanSpeedup(rep, comp, ""); gm > 0 {
			labels = append(labels, fmt.Sprintf("%q", comp))
			speedups = append(speedups, gm)
		}
		_, _, _, _, _, medSize := summarizeCompilerOverall(rep, comp)
		if medSize > 0 {
			sizeLabels = append(sizeLabels, fmt.Sprintf("%q", comp))
			sizes = append(sizes, medSize)
		}
	}
	if len(labels) == 0 && len(sizeLabels) == 0 {
		return
	}

	sb.WriteString("## Headline Charts (Mermaid)\n\n")
	if len(labels) > 0 {
		maxS := 1.0
		var vals []string
		for _, v := range speedups {
			if v > maxS {
				maxS = v
			}
			vals = append(vals, fmt.Sprintf("%.2f", v))
		}
		sb.WriteString("```mermaid\nxychart-beta\n")
		sb.WriteString("    title \"Overall Geometric-Mean Speedup vs Go (higher is better)\"\n")
		sb.WriteString(fmt.Sprintf("    x-axis [%s]\n", strings.Join(labels, ", ")))
		sb.WriteString(fmt.Sprintf("    y-axis \"Speedup vs Go (x, higher is better)\" 0 --> %.2f\n", niceAxisMax(maxS)))
		sb.WriteString(fmt.Sprintf("    bar [%s]\n", strings.Join(vals, ", ")))
		sb.WriteString("```\n\n")
	}
	if len(sizeLabels) > 0 {
		maxK := 100.0
		var vals []string
		for _, v := range sizes {
			if v > maxK {
				maxK = v
			}
			vals = append(vals, fmt.Sprintf("%.1f", v))
		}
		sb.WriteString("```mermaid\nxychart-beta\n")
		sb.WriteString("    title \"Median Stripped Binary Size in KiB (lower is better)\"\n")
		sb.WriteString(fmt.Sprintf("    x-axis [%s]\n", strings.Join(sizeLabels, ", ")))
		sb.WriteString(fmt.Sprintf("    y-axis \"Binary Size (KiB, lower is better)\" 0 --> %.0f\n", niceAxisMax(maxK)))
		sb.WriteString(fmt.Sprintf("    bar [%s]\n", strings.Join(vals, ", ")))
		sb.WriteString("```\n\n")
	}
	_ = meta
}

func countParityStats(rep *SuiteReport) (verified, total, mismatches int) {
	total = len(rep.Benchmarks)
	for _, b := range rep.Benchmarks {
		hasPass := false
		hasMismatch := false
		for _, r := range b.Compilers {
			if r.Status == "PASS" {
				hasPass = true
			}
			if r.Status == "MISMATCH" {
				hasMismatch = true
				mismatches++
			}
		}
		if hasPass && !hasMismatch {
			verified++
		}
	}
	return verified, total, mismatches
}

func reportHasWarmBuilds(rep *SuiteReport) bool {
	for _, b := range rep.Benchmarks {
		for _, r := range b.Compilers {
			if r.WarmBuildMS > 0 {
				return true
			}
		}
	}
	return false
}

func summarizeCompilerOverall(rep *SuiteReport, comp string) (pass, attempted int, geomeanSpeedup, medBuildMS, medWarmMS, medSizeKiB float64) {
	var speedups, builds, warms, sizes []float64
	for _, b := range rep.Benchmarks {
		for _, r := range b.Compilers {
			if r.Compiler != comp {
				continue
			}
			if r.Status == "SKIP" || r.Status == "UNAVAILABLE" {
				continue
			}
			attempted++
			if r.Status == "PASS" {
				pass++
				if r.SpeedupVsGo > 0 {
					speedups = append(speedups, r.SpeedupVsGo)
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
				if !b.Wasm && r.StrippedBytes > 0 {
					sizes = append(sizes, float64(r.StrippedBytes)/1024.0)
				}
			}
		}
	}
	geomeanSpeedup = geomean(speedups)
	if len(builds) > 0 {
		medBuildMS, _, _, _ = summarizeFloats(builds)
	}
	if len(warms) > 0 {
		medWarmMS, _, _, _ = summarizeFloats(warms)
	}
	if len(sizes) > 0 {
		medSizeKiB, _, _, _ = summarizeFloats(sizes)
	}
	return pass, attempted, geomeanSpeedup, medBuildMS, medWarmMS, medSizeKiB
}

func maxBenchmarkSpeedup(b BenchmarkReport) float64 {
	best := 1.0
	for _, r := range b.Compilers {
		if r.Status == "PASS" && r.SpeedupVsGo > best {
			best = r.SpeedupVsGo
		}
	}
	return best
}

// renderUnicodeBar constructs a relative block bar using pure 7-bit ASCII Go escapes
// (\u2588 full block and \u2591 light shade) so source code stays 7-bit ASCII.
func renderUnicodeBar(val, maxVal float64, width int) string {
	if width <= 0 {
		width = 10
	}
	if val <= 0 || maxVal <= 0 {
		return strings.Repeat("\u2591", width)
	}
	filled := int(math.Round((val / maxVal) * float64(width)))
	if filled < 1 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("\u2588", filled) + strings.Repeat("\u2591", width-filled)
}

func formatSpeedupBadge(comp string, speedup float64) string {
	if speedup <= 0 {
		return "-"
	}
	if comp == "go" && math.Abs(speedup-1.0) < 0.005 {
		return "`1.00x (ref)`"
	}
	if speedup >= 1.50 {
		return fmt.Sprintf("**%.2fx**", speedup)
	}
	return fmt.Sprintf("%.2fx", speedup)
}
