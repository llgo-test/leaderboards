package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/llgo-test/leaderboards/internal/isa"
	"github.com/llgo-test/leaderboards/internal/registry"
)

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func main() {
	rulesPath := flag.String("rules", "registry/isa-rules.json", "path to isa-rules.json")
	arch := flag.String("arch", runtime.GOARCH, "target architecture (amd64 or arm64)")
	benchFilter := flag.String("bench", "all", "benchmark ID filter (or 'all')")
	binDir := flag.String("bin-dir", "", "directory containing <bench>__<compiler> binaries from benchrun --keep-bins")
	objdumpFlag := flag.String("objdump", "", "path to llvm-objdump or objdump")
	jsonOut := flag.String("json-out", "", "optional path to write JSON audit report")
	strictFlag := flag.String("strict", "", "comma-separated compilers that must PASS every matched rule")
	var binFlags multiFlag
	flag.Var(&binFlags, "bin", "explicit compiler=binary_path pair (repeatable, used with --bench)")
	flag.Parse()

	if *arch != "amd64" && *arch != "arm64" {
		fmt.Fprintf(os.Stderr, "isa-audit: unsupported arch %q (want amd64 or arm64)\n", *arch)
		os.Exit(2)
	}

	objdumpBin, err := isa.DetectObjdump(*objdumpFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "isa-audit: %v\n", err)
		os.Exit(1)
	}

	rulesReg, err := registry.LoadISARulesFromPath(*rulesPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "isa-audit: %v\n", err)
		os.Exit(1)
	}

	explicitBins := make(map[string]string)
	for _, spec := range binFlags {
		comp, path, ok := strings.Cut(spec, "=")
		if !ok || comp == "" || path == "" {
			fmt.Fprintf(os.Stderr, "isa-audit: invalid --bin %q (want compiler=path)\n", spec)
			os.Exit(2)
		}
		explicitBins[comp] = path
	}

	// Discover binaries per (benchmark, compiler) from --bin-dir or --bin.
	binsByBench := make(map[string]map[string]string)
	compSet := make(map[string]bool)

	if *binDir != "" {
		entries, err := os.ReadDir(*binDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "isa-audit: read bin-dir %s: %v\n", *binDir, err)
			os.Exit(1)
		}
		for _, e := range entries {
			if e.IsDir() || strings.HasSuffix(e.Name(), ".strip-tmp") || strings.HasSuffix(e.Name(), ".wasm") {
				continue
			}
			benchID, comp, ok := strings.Cut(e.Name(), "__")
			if !ok || benchID == "" || comp == "" {
				continue
			}
			if binsByBench[benchID] == nil {
				binsByBench[benchID] = make(map[string]string)
			}
			binsByBench[benchID][comp] = filepath.Join(*binDir, e.Name())
			compSet[comp] = true
		}
	}

	for comp, path := range explicitBins {
		targetBench := *benchFilter
		if targetBench == "all" {
			fmt.Fprintln(os.Stderr, "isa-audit: --bin requires --bench=<benchmark_id>")
			os.Exit(2)
		}
		if binsByBench[targetBench] == nil {
			binsByBench[targetBench] = make(map[string]string)
		}
		binsByBench[targetBench][comp] = path
		compSet[comp] = true
	}

	compilers := make([]string, 0, len(compSet))
	for c := range compSet {
		compilers = append(compilers, c)
	}
	sortCompilers(compilers)

	report := &isa.AuditReport{
		Arch:      *arch,
		Objdump:   filepath.Base(objdumpBin),
		Compilers: compilers,
	}

	strictSet := make(map[string]bool)
	for _, s := range strings.Split(*strictFlag, ",") {
		if t := strings.TrimSpace(s); t != "" {
			strictSet[t] = true
		}
	}
	strictFailures := 0

	for _, rule := range rulesReg.Rules {
		if *benchFilter != "all" && rule.Benchmark != *benchFilter {
			continue
		}
		benchBins := binsByBench[rule.Benchmark]
		if len(benchBins) == 0 {
			continue
		}
		symRe, err := regexp.Compile(rule.SymbolRegex)
		if err != nil {
			fmt.Fprintf(os.Stderr, "isa-audit: rule %s invalid symbol_regex: %v\n", rule.ID, err)
			os.Exit(1)
		}
		archRule := rule.ARM64
		if *arch == "amd64" {
			archRule = rule.AMD64
		}

		ra := isa.RuleAudit{
			RuleID:    rule.ID,
			Benchmark: rule.Benchmark,
			Feature:   rule.Feature,
			Arch:      *arch,
		}
		for _, comp := range compilers {
			binPath, ok := benchBins[comp]
			if !ok {
				continue
			}
			syms, lines, err := isa.DisassembleSymbols(objdumpBin, binPath, symRe)
			if err != nil {
				fmt.Fprintf(os.Stderr, "isa-audit: %s (%s): %v\n", rule.ID, comp, err)
				os.Exit(1)
			}
			cell, err := isa.EvaluateDisassembly(comp, syms, lines, archRule)
			if err != nil {
				fmt.Fprintf(os.Stderr, "isa-audit: %s (%s): %v\n", rule.ID, comp, err)
				os.Exit(1)
			}
			ra.Cells = append(ra.Cells, cell)
			if strictSet[comp] && cell.Status != "PASS" {
				strictFailures++
			}
		}
		report.Results = append(report.Results, ra)
	}

	fmt.Print(isa.RenderMarkdown(report))

	if *jsonOut != "" {
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "isa-audit: encode JSON: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(*jsonOut, append(encoded, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "isa-audit: write %s: %v\n", *jsonOut, err)
			os.Exit(1)
		}
	}

	if strictFailures > 0 {
		fmt.Fprintf(os.Stderr, "isa-audit: %d strict compiler check(s) did not PASS\n", strictFailures)
		os.Exit(1)
	}
}

func sortCompilers(comps []string) {
	order := map[string]int{
		"go":      1,
		"llgo":    2,
		"llgo-o3": 3,
		"clang":   4,
		"clang++": 5,
		"carve":   6,
		"rustc":   7,
		"zig":     8,
	}
	sort.Slice(comps, func(i, j int) bool {
		oi, oki := order[comps[i]]
		oj, okj := order[comps[j]]
		if oki && okj && oi != oj {
			return oi < oj
		}
		if oki != okj {
			return oki
		}
		return comps[i] < comps[j]
	})
}
