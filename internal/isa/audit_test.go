package isa

import (
	"regexp"
	"strings"
	"testing"

	"github.com/xgo-dev/llgo-leaderboards/internal/registry"
)

func TestExtractAndEvaluateARM64PassAndFallback(t *testing.T) {
	disasm := `
Disassembly of section __TEXT,__text:

0000000100001000 <_dot_autovec_f64>:
100001000: 4e60cc20 fmla v0.2d, v1.2d, v0.2d
100001004: 4e62cc62 fmla v2.2d, v3.2d, v2.2d
100001008: d65f03c0 ret

0000000100001020 <_main.dotAutoVecF64>:
100001020: 1e610800 fmul d0, d0, d1
100001024: 1e622800 fadd d0, d0, d2
100001028: d65f03c0 ret

0000000100001040 <_main.hwFMALoop>:
100001040: 94000100 bl 0x100001440 <math.FMA>
100001044: d65f03c0 ret
`
	archRule := registry.ISAArchRule{
		RequireAny: []string{`\bfmla\s+v[0-9]+\.2d\b`, `\bfmul\s+v[0-9]+\.2d\b`},
		MinMatches: 2,
	}

	// Clang NEON vector function (ELF syntax) -> PASS.
	syms, lines := ExtractMatchingFunctions(disasm, regexp.MustCompile(`dot_autovec_f64`))
	cell, err := EvaluateDisassembly("clang", syms, lines, archRule)
	if err != nil {
		t.Fatalf("eval clang: %v", err)
	}
	if cell.Status != "PASS" || cell.MatchCount != 2 {
		t.Fatalf("clang cell = %+v, want PASS with 2 matches", cell)
	}

	// Apple Mach-O dot-suffix NEON syntax -> PASS.
	machoDisasm := `
0000000100057960 <_main.saxpyAutoVecF32>:
100057974: 4f801025 fmla.4s v5, v1, v0[0]
100057978: 4f801046 fmla.4s v6, v2, v0[0]
10005797c: d65f03c0 ret
`
	appleRule := registry.ISAArchRule{
		RequireAny: []string{`\bfmla\.4s\b`, `\bfmla\s+v[0-9]+\.4s\b`},
		MinMatches: 2,
	}
	syms, lines = ExtractMatchingFunctions(machoDisasm, regexp.MustCompile(`saxpyAutoVecF32`))
	cell, err = EvaluateDisassembly("llgo", syms, lines, appleRule)
	if err != nil {
		t.Fatalf("eval llgo macho: %v", err)
	}
	if cell.Status != "PASS" || cell.MatchCount != 2 {
		t.Fatalf("llgo macho cell = %+v, want PASS with 2 matches", cell)
	}

	// Go scalar-only function -> FALLBACK.
	syms, lines = ExtractMatchingFunctions(disasm, regexp.MustCompile(`dotAutoVecF64`))
	cell, err = EvaluateDisassembly("go", syms, lines, archRule)
	if err != nil {
		t.Fatalf("eval go: %v", err)
	}
	if cell.Status != "FALLBACK" {
		t.Fatalf("go cell = %+v, want FALLBACK", cell)
	}

	// Forbidden software call -> FALLBACK.
	fmaRule := registry.ISAArchRule{
		RequireAny: []string{`\bfmadd\s+d[0-9]+\b`},
		ForbidAny:  []string{`\bbl\s+.*math\.FMA\b`},
		MinMatches: 1,
	}
	syms, lines = ExtractMatchingFunctions(disasm, regexp.MustCompile(`hwFMALoop`))
	cell, err = EvaluateDisassembly("go", syms, lines, fmaRule)
	if err != nil {
		t.Fatalf("eval fma: %v", err)
	}
	if cell.Status != "FALLBACK" || len(cell.ForbidHits) == 0 {
		t.Fatalf("fma cell = %+v, want FALLBACK with forbid hit", cell)
	}

	// Missing symbol -> MISSING.
	syms, lines = ExtractMatchingFunctions(disasm, regexp.MustCompile(`nonExistentSymbol`))
	cell, err = EvaluateDisassembly("llgo", syms, lines, archRule)
	if err != nil {
		t.Fatalf("eval missing: %v", err)
	}
	if cell.Status != "MISSING" {
		t.Fatalf("missing cell = %+v, want MISSING", cell)
	}

	md := RenderMarkdown(&AuditReport{
		Arch:      "arm64",
		Objdump:   "llvm-objdump",
		Compilers: []string{"go", "clang"},
		Results: []RuleAudit{
			{
				RuleID:    "autovec-dot-f64",
				Benchmark: "simd_autovec",
				Feature:   "SIMD FP64",
				Arch:      "arm64",
				Cells:     []CellResult{{Compiler: "go", Status: "FALLBACK", Detail: "scalar"}, {Compiler: "clang", Status: "PASS", Detail: "fmla x2"}},
			},
		},
	})
	if !strings.Contains(md, "**PASS** (fmla x2)") || !strings.Contains(md, "FALLBACK (scalar)") {
		t.Fatalf("unexpected markdown:\n%s", md)
	}
}
