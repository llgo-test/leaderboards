package bench

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

func buildCompilerMetaMap(rep *SuiteReport) map[string]CompilerStatus {
	m := make(map[string]CompilerStatus)
	for _, d := range defaultCompilerDefs() {
		m[d.ID] = CompilerStatus{
			ID:            d.ID,
			DisplayName:   d.DisplayName,
			Family:        d.Family,
			Language:      d.Language,
			ColorHex:      d.ColorHex,
			WasmSupported: d.WasmSupported,
		}
	}
	for _, ci := range rep.CompilerInfo {
		m[ci.ID] = ci
	}
	fallbackPalette := []string{"#2563EB", "#D97706", "#059669", "#7C3AED", "#DC2626", "#0891B2"}
	idx := 0
	for _, id := range rep.Compilers {
		if _, ok := m[id]; !ok {
			m[id] = CompilerStatus{
				ID:          id,
				DisplayName: id,
				Family:      "systems",
				Language:    id,
				ColorHex:    fallbackPalette[idx%len(fallbackPalette)],
			}
			idx++
		}
	}
	return m
}

func orderedPassingCompilers(rep *SuiteReport, family string) []string {
	meta := buildCompilerMetaMap(rep)
	passed := make(map[string]bool)
	for _, b := range rep.Benchmarks {
		for _, r := range b.Compilers {
			if r.Status == "PASS" {
				passed[r.Compiler] = true
			}
		}
	}
	var out []string
	seen := make(map[string]bool)
	for _, c := range rep.Compilers {
		if passed[c] && !seen[c] {
			if family == "" || meta[c].Family == family {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	for c := range passed {
		if !seen[c] && (family == "" || meta[c].Family == family) {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func orderedActiveCompilersByFamily(rep *SuiteReport, family string) []string {
	meta := buildCompilerMetaMap(rep)
	active := make(map[string]bool)
	for _, b := range rep.Benchmarks {
		for _, r := range b.Compilers {
			if r.Status != "SKIP" && r.Status != "UNAVAILABLE" {
				active[r.Compiler] = true
			}
		}
	}
	var out []string
	for _, c := range rep.Compilers {
		if active[c] && meta[c].Family == family {
			out = append(out, c)
		}
	}
	return out
}

func orderedDimensions(rep *SuiteReport) []string {
	seen := make(map[string]bool)
	var dims []string
	for _, b := range rep.Benchmarks {
		if !seen[b.Dimension] {
			seen[b.Dimension] = true
			dims = append(dims, b.Dimension)
		}
	}
	pref := map[string]int{
		"compute":     1,
		"dispatch":    2,
		"cffi":        3,
		"concurrency": 4,
		"isa":         5,
		"toolchain":   6,
		"wasm":        7,
	}
	sort.Slice(dims, func(i, j int) bool {
		pi, oki := pref[dims[i]]
		pj, okj := pref[dims[j]]
		if oki && okj && pi != pj {
			return pi < pj
		}
		if oki != okj {
			return oki
		}
		return dims[i] < dims[j]
	})
	return dims
}

func compilerGeomeanSpeedup(rep *SuiteReport, comp, dim string) float64 {
	var vals []float64
	for _, b := range rep.Benchmarks {
		if dim != "" && b.Dimension != dim {
			continue
		}
		for _, r := range b.Compilers {
			if r.Compiler == comp && r.Status == "PASS" && r.SpeedupVsGo > 0 {
				vals = append(vals, r.SpeedupVsGo)
			}
		}
	}
	return geomean(vals)
}

func geomean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sumLog := 0.0
	for _, v := range vals {
		if v <= 0 {
			return 0
		}
		sumLog += math.Log(v)
	}
	return math.Exp(sumLog / float64(len(vals)))
}

func indexRunsByCompiler(b BenchmarkReport) map[string]CompilerRun {
	m := make(map[string]CompilerRun, len(b.Compilers))
	for _, r := range b.Compilers {
		m[r.Compiler] = r
	}
	return m
}

func bestGoBaselineMS(b BenchmarkReport) float64 {
	for _, r := range b.Compilers {
		if r.Compiler == "go" && r.Status == "PASS" && r.MedianMS > 0 {
			return r.MedianMS
		}
	}
	for _, r := range b.Compilers {
		if r.Status == "PASS" && r.MedianMS > 0 {
			return r.MedianMS
		}
	}
	return 0
}

func dimensionTitle(dim string) string {
	switch dim {
	case "compute":
		return "Compute"
	case "dispatch":
		return "Call Dispatch"
	case "cffi":
		return "C FFI Interop"
	case "concurrency":
		return "Concurrency & Net"
	case "isa":
		return "ISA / SIMD / AI"
	case "toolchain":
		return "Toolchain & Footprint"
	case "wasm":
		return "WebAssembly (Wasm32)"
	default:
		if dim == "" {
			return "Other"
		}
		return strings.ToUpper(dim[:1]) + dim[1:]
	}
}

func niceAxisMax(v float64) float64 {
	if v <= 0 {
		return 1.0
	}
	padded := v * 1.12
	exp := math.Pow(10, math.Floor(math.Log10(padded)))
	norm := padded / exp
	switch {
	case norm <= 1.2:
		return 1.2 * exp
	case norm <= 1.5:
		return 1.5 * exp
	case norm <= 2.0:
		return 2.0 * exp
	case norm <= 2.5:
		return 2.5 * exp
	case norm <= 3.0:
		return 3.0 * exp
	case norm <= 4.0:
		return 4.0 * exp
	case norm <= 5.0:
		return 5.0 * exp
	case norm <= 8.0:
		return 8.0 * exp
	default:
		return 10.0 * exp
	}
}

func formatKiB(kib float64) string {
	if kib >= 1024 {
		return fmt.Sprintf("%.2f MiB", kib/1024.0)
	}
	return fmt.Sprintf("%.1f KiB", kib)
}

func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return r.Replace(s)
}
