package bench

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// RenderMarkdown formats a SuiteReport into clean Markdown tables.
func RenderMarkdown(rep *SuiteReport) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## Benchmark Results (%s/%s, runs=%d, quick=%v)\n\n",
		rep.GOOS, rep.GOARCH, rep.Runs, rep.Quick))
	sb.WriteString("> Legend: **\u2191 higher is better** (`Speedup vs Go`, `qps`); **\u2193 lower is better** (`Median`, `IQR`, `Min..Max`, `Build`, `Stripped`, `Peak RSS`, `ns/op`, `us/op`, `p99`).\n\n")
	sb.WriteString("| Dimension | Benchmark | Compiler | Status | Median (ms \u2193) | IQR (ms \u2193) | Min..Max (ms \u2193) | vs Go (x \u2191) | Build (ms \u2193) | Stripped (KiB \u2193) | Peak RSS (KiB \u2193) | Checksum |\n")
	sb.WriteString("|---|---|---|---|---:|---:|---|---:|---:|---:|---:|---|\n")

	for _, b := range rep.Benchmarks {
		for _, c := range b.Compilers {
			if c.Status == "SKIP" {
				continue
			}
			if c.Status != "PASS" {
				sb.WriteString(fmt.Sprintf("| %s | `%s` | `%s` | **%s** | - | - | - | - | %.1f | - | - | %s |\n",
					b.Dimension, b.ID, c.Compiler, c.Status, c.BuildMS, truncate(c.Error, 48)))
				continue
			}
			vsGo := "-"
			if c.SpeedupVsGo > 0 {
				vsGo = fmt.Sprintf("%.2fx", c.SpeedupVsGo)
			}
			sb.WriteString(fmt.Sprintf("| %s | `%s` | `%s` | PASS | %.2f | %.2f | %.2f..%.2f | %s | %.1f | %.1f | %d | `%s` |\n",
				b.Dimension, b.ID, c.Compiler,
				c.MedianMS, c.IQRMS, c.MinMS, c.MaxMS, vsGo,
				c.BuildMS, float64(c.StrippedBytes)/1024.0, c.MaxRSSKB, truncate(c.Checksum, 20)))
		}
	}

	// Render per-subcase breakdown when benchmarks report multiple sub-results.
	for _, b := range rep.Benchmarks {
		subNames := collectSubNames(b)
		if len(subNames) <= 1 {
			continue
		}
		sb.WriteString(fmt.Sprintf("\n### Sub-Benchmarks: `%s` (%s)\n\n", b.ID, b.Title))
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
			sb.WriteString(fmt.Sprintf("| `%s` | %s |", subName, inferSubcaseGoal(passComps, subName)))
			for _, c := range passComps {
				cell := "-"
				for _, sr := range c.SubResults {
					if sr.Name == subName {
						cell = formatSubCell(sr)
						break
					}
				}
				sb.WriteString(fmt.Sprintf(" %s |", cell))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func collectSubNames(b BenchmarkReport) []string {
	seen := make(map[string]bool)
	var names []string
	for _, c := range b.Compilers {
		if c.Status != "PASS" {
			continue
		}
		for _, sr := range c.SubResults {
			if !seen[sr.Name] {
				seen[sr.Name] = true
				names = append(names, sr.Name)
			}
		}
	}
	return names
}

func formatSubCell(sr SubResult) string {
	if qps, ok := sr.Extras["qps"]; ok {
		if p99, ok2 := sr.Extras["p99_us"]; ok2 {
			return fmt.Sprintf("%s qps (p99=%sus)", qps, p99)
		}
		return fmt.Sprintf("%s qps", qps)
	}
	if sr.NSPerOp > 0 {
		if sr.NSPerOp < 1000 {
			return fmt.Sprintf("%.2f ns/op", sr.NSPerOp)
		}
		return fmt.Sprintf("%.2f us/op", sr.NSPerOp/1000.0)
	}
	if sr.ElapsedNS > 0 {
		return fmt.Sprintf("%.2f ms", float64(sr.ElapsedNS)/1e6)
	}
	if len(sr.Extras) > 0 {
		keys := make([]string, 0, len(sr.Extras))
		for k := range sr.Extras {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var parts []string
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%s", k, sr.Extras[k]))
		}
		return strings.Join(parts, " ")
	}
	return "-"
}

func inferSubcaseGoal(passComps []CompilerRun, subName string) string {
	hasQPS := false
	hasP99 := false
	hasNS := false
	hasUS := false
	hasElapsed := false
	for _, c := range passComps {
		for _, sr := range c.SubResults {
			if sr.Name != subName {
				continue
			}
			if _, ok := sr.Extras["qps"]; ok {
				hasQPS = true
				if _, ok2 := sr.Extras["p99_us"]; ok2 {
					hasP99 = true
				}
			} else if sr.NSPerOp > 0 {
				if sr.NSPerOp >= 1000 {
					hasUS = true
				} else {
					hasNS = true
				}
			} else if sr.ElapsedNS > 0 {
				hasElapsed = true
			}
		}
	}
	if hasQPS {
		if hasP99 {
			return "qps \u2191 (p99 us \u2193)"
		}
		return "qps \u2191"
	}
	if hasNS && hasUS {
		return "ns/op or us/op \u2193"
	}
	if hasUS {
		return "us/op \u2193"
	}
	if hasNS {
		return "ns/op \u2193"
	}
	if hasElapsed {
		return "ms \u2193"
	}
	return "-"
}

func bestSubcaseCompiler(passComps []CompilerRun, subName string) string {
	bestComp := ""
	bestVal := 0.0
	higherBetter := false
	found := false
	for _, c := range passComps {
		for _, sr := range c.SubResults {
			if sr.Name != subName {
				continue
			}
			if rawQPS, ok := sr.Extras["qps"]; ok {
				v, err := strconv.ParseFloat(strings.TrimSpace(rawQPS), 64)
				if err != nil || v <= 0 {
					continue
				}
				if !found || v > bestVal {
					found = true
					higherBetter = true
					bestVal = v
					bestComp = c.Compiler
				}
				continue
			}
			var v float64
			if sr.NSPerOp > 0 {
				v = sr.NSPerOp
			} else if sr.ElapsedNS > 0 {
				v = float64(sr.ElapsedNS)
			} else {
				continue
			}
			if !found || (!higherBetter && v < bestVal) {
				found = true
				bestVal = v
				bestComp = c.Compiler
			}
		}
	}
	return bestComp
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
