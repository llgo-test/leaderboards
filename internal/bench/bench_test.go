package bench

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xgo-dev/llgo-leaderboards/internal/isa"
	"github.com/xgo-dev/llgo-leaderboards/internal/registry"
)

func TestParseStdout(t *testing.T) {
	raw := strings.Join([]string{
		"RESULT direct checksum=1234abcd ops=1000000 elapsed_ns=2500000",
		"RESULT http_plaintext checksum=deadbeef ops=5000 elapsed_ns=50000000 qps=100000 p50_us=42 p99_us=180",
		"CHECKSUM cafebabe",
	}, "\n")

	parsed := ParseStdout(raw)
	if parsed.checksum != "cafebabe" {
		t.Fatalf("checksum = %q, want cafebabe", parsed.checksum)
	}
	if len(parsed.subs) != 2 {
		t.Fatalf("len(subs) = %d, want 2", len(parsed.subs))
	}
	if parsed.subs[0].Name != "direct" || math.Abs(parsed.subs[0].NSPerOp-2.5) > 1e-9 {
		t.Fatalf("unexpected sub[0]: %+v", parsed.subs[0])
	}
	if parsed.subs[1].Extras["qps"] != "100000" || parsed.subs[1].Extras["p99_us"] != "180" {
		t.Fatalf("unexpected sub[1] extras: %+v", parsed.subs[1].Extras)
	}
}

func TestSummarizeFloats(t *testing.T) {
	vals := []float64{10, 2, 4, 8, 6}
	med, iqr, minV, maxV := summarizeFloats(vals)
	if med != 6 || iqr != 4 || minV != 2 || maxV != 10 {
		t.Fatalf("got med=%v iqr=%v min=%v max=%v, want 6, 4, 2, 10", med, iqr, minV, maxV)
	}
}

func TestSpecBackwardCompatibleAndExtendedFields(t *testing.T) {
	raw := `{
		"id": "nbody",
		"dimension": "compute",
		"title": "N-Body",
		"go_dir": ".",
		"c_sources": ["c/main.c"],
		"blood_src": "blood/main.blood",
		"taut_src": "taut/main.taut",
		"sources": {"mojo": "mojo/main.mojo"},
		"compiler_flags": {"marmot": ["-O", "3"]},
		"wasm": true,
		"skip_compilers": ["tinygo"]
	}`
	var s Spec
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatalf("unmarshal extended spec: %v", err)
	}
	if s.BloodSrc != "blood/main.blood" || s.TautSrc != "taut/main.taut" || !s.Wasm {
		t.Fatalf("unexpected extended spec fields: %+v", s)
	}
	if !specSkipsCompiler(s, "tinygo") || specSkipsCompiler(s, "llgo") {
		t.Fatalf("specSkipsCompiler mismatch")
	}

	mojoDef := registry.CompilerDef{ID: "mojo", SourceKey: "sources:mojo", BuildMode: "template"}
	if !specSupportsCompilerDef(s, mojoDef) {
		t.Fatalf("expected mojo source support from Sources map")
	}
	bloodDef := registry.CompilerDef{ID: "blood", SourceKey: "blood_src", BuildMode: "blood"}
	if !specSupportsCompilerDef(s, bloodDef) {
		t.Fatalf("expected blood source support")
	}
}

func TestExpandTemplateCmd(t *testing.T) {
	tmpl := []string{"{bin}", "build", "{flags}", "{src}", "-o", "{out}"}
	got := expandTemplateCmd(tmpl, "/usr/bin/tool", "/tmp/a.src", "/tmp", "/tmp/a.out", []string{"-O3", "--fast"})
	want := []string{"/usr/bin/tool", "build", "-O3", "--fast", "/tmp/a.src", "-o", "/tmp/a.out"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v, want %v", got, want)
	}

	gotEmptyFlags := expandTemplateCmd(tmpl, "/usr/bin/tool", "/tmp/a.src", "/tmp", "/tmp/a.out", nil)
	wantEmptyFlags := []string{"/usr/bin/tool", "build", "/tmp/a.src", "-o", "/tmp/a.out"}
	if strings.Join(gotEmptyFlags, "|") != strings.Join(wantEmptyFlags, "|") {
		t.Fatalf("got %v, want %v", gotEmptyFlags, wantEmptyFlags)
	}
}

func TestMeasureWasmSizes(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sample.wasm")
	data := []byte(strings.Repeat("\x00asm\x01\x00\x00\x00hello-wasm-payload", 64))
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatalf("write sample wasm: %v", err)
	}
	raw, gz, err := measureWasmSizes(p)
	if err != nil {
		t.Fatalf("measureWasmSizes error: %v", err)
	}
	if raw != int64(len(data)) {
		t.Fatalf("raw = %d, want %d", raw, len(data))
	}
	if gz <= 0 || gz >= raw {
		t.Fatalf("expected compressed gzip size (0 < %d < %d)", gz, raw)
	}
}

func sampleRichReport() *SuiteReport {
	return &SuiteReport{
		Timestamp: "2026-12-26T06:30:00Z",
		GOOS:      "darwin",
		GOARCH:    "arm64",
		HostCPU:   "Apple M4 Max",
		Runs:      5,
		Warmup:    1,
		Quick:     false,
		Compilers: []string{"go", "llgo", "marmot", "clang", "rustc", "blood", "taut"},
		CompilerInfo: []CompilerStatus{
			{ID: "go", DisplayName: "Go (gc)", Family: "go", Language: "Go", ColorHex: "#00ADD8", Available: true, Version: "go1.27.4", WasmSupported: true},
			{ID: "llgo", DisplayName: "LLGo (-O2)", Family: "go", Language: "Go", ColorHex: "#2563EB", Available: true, Version: "llgo newgen-dev", WasmSupported: true},
			{ID: "marmot", DisplayName: "Marmot (MLIR)", Family: "go", Language: "Go", ColorHex: "#D97706", Available: true, Version: "marmot v0.2.0", WasmSupported: true},
			{ID: "clang", DisplayName: "Clang (C)", Family: "systems", Language: "C", ColorHex: "#475569", Available: true, Version: "clang 23.1.7", WasmSupported: false},
			{ID: "rustc", DisplayName: "Rust (rustc)", Family: "systems", Language: "Rust", ColorHex: "#EA580C", Available: true, Version: "rustc 1.100.0", WasmSupported: true},
			{ID: "blood", DisplayName: "Blood", Family: "systems", Language: "Blood", ColorHex: "#DC2626", Available: true, Version: "blood 0.0.23", WasmSupported: true},
			{ID: "taut", DisplayName: "Taut", Family: "verified", Language: "Taut", ColorHex: "#7C3AED", Available: true, Version: "taut 0.6.1", WasmSupported: true},
			{ID: "mojo", DisplayName: "Mojo", Family: "systems", Language: "Mojo", ColorHex: "#E11D48", Available: false, Version: "UNAVAILABLE", InstallRecipe: "Install Mojo SDK"},
		},
		Benchmarks: []BenchmarkReport{
			{
				ID:          "nbody",
				Dimension:   "compute",
				Title:       "N-Body Orbital Simulation",
				RefChecksum: "deadbeef1234",
				RefCompiler: "go",
				Compilers: []CompilerRun{
					{Compiler: "go", CompilerFamily: "go", Status: "PASS", MedianMS: 100, IQRMS: 2, MinMS: 99, MaxMS: 102, SpeedupVsGo: 1.0, BuildMS: 120, ColdBuildMS: 120, WarmBuildMS: 45, StrippedBytes: 1500 * 1024, MaxRSSKB: 4096, Checksum: "deadbeef1234"},
					{Compiler: "llgo", CompilerFamily: "go", Status: "PASS", MedianMS: 42, IQRMS: 1, MinMS: 41, MaxMS: 43, SpeedupVsGo: 2.38, BuildMS: 220, ColdBuildMS: 220, WarmBuildMS: 80, StrippedBytes: 620 * 1024, MaxRSSKB: 2048, Checksum: "deadbeef1234"},
					{Compiler: "marmot", CompilerFamily: "go", Status: "PASS", MedianMS: 48, IQRMS: 1, MinMS: 47, MaxMS: 49, SpeedupVsGo: 2.08, BuildMS: 310, ColdBuildMS: 310, StrippedBytes: 420 * 1024, MaxRSSKB: 2100, Checksum: "deadbeef1234"},
					{Compiler: "clang", CompilerFamily: "systems", Status: "PASS", MedianMS: 40, IQRMS: 0.5, MinMS: 39.5, MaxMS: 40.5, SpeedupVsGo: 2.50, BuildMS: 90, ColdBuildMS: 90, StrippedBytes: 40 * 1024, MaxRSSKB: 1200, Checksum: "deadbeef1234"},
					{Compiler: "blood", CompilerFamily: "systems", Status: "PASS", MedianMS: 44, IQRMS: 0.8, MinMS: 43, MaxMS: 45, SpeedupVsGo: 2.27, BuildMS: 410, ColdBuildMS: 410, StrippedBytes: 180 * 1024, MaxRSSKB: 1800, Checksum: "deadbeef1234"},
					{Compiler: "taut", CompilerFamily: "verified", Status: "PASS", MedianMS: 41, IQRMS: 0.7, MinMS: 40, MaxMS: 42, SpeedupVsGo: 2.44, BuildMS: 180, ColdBuildMS: 180, StrippedBytes: 24 * 1024, MaxRSSKB: 1400, Checksum: "deadbeef1234"},
				},
			},
			{
				ID:          "http_server",
				Dimension:   "concurrency",
				Title:       "Loopback HTTP Server",
				RefChecksum: "cafebabe0001",
				RefCompiler: "go",
				Compilers: []CompilerRun{
					{
						Compiler: "go", CompilerFamily: "go", Status: "PASS", MedianMS: 200, IQRMS: 4, SpeedupVsGo: 1.0, BuildMS: 180, StrippedBytes: 4200 * 1024, MaxRSSKB: 12000, Checksum: "cafebabe0001",
						SubResults: []SubResult{{Name: "plaintext", Ops: 50000, ElapsedNS: 200000000, Extras: map[string]string{"qps": "250000", "p99_us": "140"}}},
					},
					{
						Compiler: "llgo", CompilerFamily: "go", Status: "PASS", MedianMS: 175, IQRMS: 3, SpeedupVsGo: 1.14, BuildMS: 350, StrippedBytes: 2800 * 1024, MaxRSSKB: 9600, Checksum: "cafebabe0001",
						SubResults: []SubResult{{Name: "plaintext", Ops: 50000, ElapsedNS: 175000000, Extras: map[string]string{"qps": "285000", "p99_us": "115"}}},
					},
					{
						Compiler: "marmot", CompilerFamily: "go", Status: "BUILD_FAIL", BuildMS: 150, Error: "net/http unsupported",
					},
					{
						Compiler: "rustc", CompilerFamily: "systems", Status: "PASS", MedianMS: 160, IQRMS: 3, SpeedupVsGo: 1.25, BuildMS: 520, StrippedBytes: 900 * 1024, MaxRSSKB: 6400, Checksum: "cafebabe0001",
						SubResults: []SubResult{{Name: "plaintext", Ops: 50000, ElapsedNS: 160000000, Extras: map[string]string{"qps": "312000", "p99_us": "98"}}},
					},
				},
			},
			{
				ID:          "wasm_mandelbrot",
				Dimension:   "wasm",
				Title:       "Wasm32 Mandelbrot",
				Wasm:        true,
				RefChecksum: "feedface9999",
				RefCompiler: "go",
				Compilers: []CompilerRun{
					{Compiler: "go", CompilerFamily: "go", Status: "PASS", MedianMS: 90, IQRMS: 2, SpeedupVsGo: 1.0, BuildMS: 160, WasmBytes: 1800 * 1024, WasmGzipBytes: 540 * 1024, StrippedBytes: 1800 * 1024, WasmRuntime: "wasmtime", Checksum: "feedface9999"},
					{Compiler: "marmot", CompilerFamily: "go", Status: "PASS", MedianMS: 35, IQRMS: 1, SpeedupVsGo: 2.57, BuildMS: 240, WasmBytes: 220 * 1024, WasmGzipBytes: 78 * 1024, StrippedBytes: 220 * 1024, WasmRuntime: "wasmtime", Checksum: "feedface9999"},
					{Compiler: "blood", CompilerFamily: "systems", Status: "PASS", MedianMS: 32, IQRMS: 1, SpeedupVsGo: 2.81, BuildMS: 320, WasmBytes: 95 * 1024, WasmGzipBytes: 34 * 1024, StrippedBytes: 95 * 1024, WasmRuntime: "wasmtime", Checksum: "feedface9999"},
				},
			},
		},
	}
}

func TestRenderMarkdown(t *testing.T) {
	rep := sampleRichReport()
	md := RenderMarkdown(rep)
	if !strings.Contains(md, "2.38x") || !strings.Contains(md, "`nbody`") {
		t.Fatalf("unexpected rendered markdown:\n%s", md)
	}
}

func TestGenerateChartsSVGs(t *testing.T) {
	rep := sampleRichReport()
	dir := t.TempDir()
	names, err := GenerateCharts(rep, dir)
	if err != nil {
		t.Fatalf("GenerateCharts error: %v", err)
	}
	if len(names) != 4 {
		t.Fatalf("generated %d charts, want 4", len(names))
	}
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		text := string(raw)
		if !strings.HasPrefix(text, "<svg ") || !strings.Contains(text, "</svg>") {
			t.Fatalf("%s is not valid SVG wrapper", name)
		}
		if !strings.Contains(text, "prefers-color-scheme: dark") {
			t.Fatalf("%s missing dark-mode CSS support", name)
		}
	}
}

func TestRenderScorecardAndHTML(t *testing.T) {
	rep := sampleRichReport()
	isaAudit := &isa.AuditReport{
		Arch:      "arm64",
		Objdump:   "llvm-objdump",
		Compilers: []string{"go", "llgo"},
		Results: []isa.RuleAudit{
			{
				RuleID:    "fma-rule",
				Benchmark: "hw_crypto_bits",
				Feature:   "FMA",
				Arch:      "arm64",
				Cells: []isa.CellResult{
					{Compiler: "go", Status: "PASS", Detail: "fmadd x4"},
					{Compiler: "llgo", Status: "PASS", Detail: "fmadd x4"},
				},
			},
		},
	}

	sc := RenderScorecard(rep, ScorecardOptions{
		ChartsRelDir: "charts",
		ISAAudit:     isaAudit,
	})
	for _, want := range []string{
		"![Overview Speedup vs Go](charts/overview_speedup.svg)",
		"![Go Compilers Matrix](charts/go_compilers_matrix.svg)",
		"![Concurrency & Network Comparison](charts/concurrency_compare.svg)",
		"![Footprint: Binary Size, Build Time & Wasm](charts/footprint_build_size.svg)",
		"```mermaid\nxychart-beta",
		"**UNAVAILABLE**",
		"<details>",
		"Metrics & Units Guide",
		"Speedup vs Go (x \u2191)",
		"Median Time (ms \u2193)",
		"Peak RSS (\u2193)",
		"Unit / Goal",
		"Wasm Gzip (-9) (\u2193)",
		"Hardware ISA Audit Matrix",
	} {
		if !strings.Contains(sc, want) {
			t.Fatalf("SCORECARD.md missing expected section %q", want)
		}
	}

	htmlDoc, err := RenderHTML(rep, isaAudit)
	if err != nil {
		t.Fatalf("RenderHTML error: %v", err)
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		"window.__EMBEDDED_DATA__ =",
		"Side-by-Side 2-Compiler Comparator",
		"Sub-Benchmark Inspector",
		"Load latest.json",
		"Hardware ISA Verification Audit",
		"Metrics and Units Guide",
		"Peak RSS (&darr;)",
		"Build Cold/Warm (ms &darr;)",
	} {
		if !strings.Contains(htmlDoc, want) {
			t.Fatalf("HTML dashboard missing expected element %q", want)
		}
	}
	if strings.Contains(htmlDoc, "https://cdn.") || strings.Contains(htmlDoc, "unpkg.com") {
		t.Fatalf("HTML dashboard must have zero external CDN dependencies")
	}
}
