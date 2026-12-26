package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xgo-dev/llgo-leaderboards/internal/bench"
	"github.com/xgo-dev/llgo-leaderboards/internal/isa"
)

func main() {
	root := flag.String("root", ".", "repository root directory")
	arena := flag.String("arena", "all", "comma-separated benchmark IDs or dimensions (or 'all')")
	compilersFlag := flag.String("compilers", "", "comma-separated compiler IDs (default: auto-detect from registry/compilers.json)")
	compilersFile := flag.String("compilers-registry", "", "optional path to compilers.json registry override")
	llgoBin := flag.String("llgo-bin", "", "path to llgo compiler binary")
	runs := flag.Int("runs", 5, "measured interleaved iterations per benchmark")
	warmup := flag.Int("warmup", 1, "warmup iterations per benchmark")
	quick := flag.Bool("quick", false, "enable quick smoke-test sizing")
	keepBins := flag.String("keep-bins", "", "directory to preserve unstripped binaries for isa-audit")
	measureWarm := flag.Bool("measure-warm-build", false, "measure warm incremental rebuild time after cold build")
	allowPartial := flag.Bool("allow-partial", false, "emit all artifacts and exit 0 even when individual compilers fail to build/run")
	jsonOut := flag.String("json-out", "", "optional path to write structured JSON report")
	mdOut := flag.String("md-out", "", "optional path to write compact Markdown report")
	scorecardOut := flag.String("scorecard-out", "", "optional path to write rich SCORECARD.md report")
	chartsDir := flag.String("charts-dir", "", "optional directory to emit SVG charts")
	htmlOut := flag.String("html-out", "", "optional path to write self-contained interactive HTML5 dashboard")
	isaAuditPath := flag.String("isa-audit", "", "optional path to isa-audit JSON report to embed in scorecard/HTML")
	renderFrom := flag.String("render-from", "", "optional path to an existing benchrun JSON report to render without re-running benchmarks")
	flag.Parse()

	var report *bench.SuiteReport
	if strings.TrimSpace(*renderFrom) != "" {
		raw, err := os.ReadFile(*renderFrom)
		if err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: read %s: %v\n", *renderFrom, err)
			os.Exit(1)
		}
		var parsed bench.SuiteReport
		if err := json.Unmarshal(raw, &parsed); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: parse %s: %v\n", *renderFrom, err)
			os.Exit(1)
		}
		report = &parsed
	} else {
		var compilers []string
		if strings.TrimSpace(*compilersFlag) != "" {
			for _, c := range strings.Split(*compilersFlag, ",") {
				if t := strings.TrimSpace(c); t != "" {
					compilers = append(compilers, t)
				}
			}
		}

		cfg := bench.Config{
			Root:             *root,
			Arena:            *arena,
			Compilers:        compilers,
			CompilersFile:    *compilersFile,
			LLGoBin:          *llgoBin,
			Runs:             *runs,
			Warmup:           *warmup,
			Quick:            *quick,
			KeepBins:         *keepBins,
			MeasureWarmBuild: *measureWarm,
			AllowPartial:     *allowPartial,
		}

		var err error
		report, err = bench.RunSuite(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: %v\n", err)
			os.Exit(1)
		}
	}

	var isaAudit *isa.AuditReport
	if *isaAuditPath != "" {
		raw, err := os.ReadFile(*isaAuditPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: read isa-audit %s: %v\n", *isaAuditPath, err)
			os.Exit(1)
		}
		var parsed isa.AuditReport
		if err := json.Unmarshal(raw, &parsed); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: parse isa-audit %s: %v\n", *isaAuditPath, err)
			os.Exit(1)
		}
		isaAudit = &parsed
	}

	md := bench.RenderMarkdown(report)
	fmt.Print(md)

	if *mdOut != "" {
		if err := writeFileWithDir(*mdOut, []byte(md)); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: write %s: %v\n", *mdOut, err)
			os.Exit(1)
		}
	}
	if *jsonOut != "" {
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: encode JSON: %v\n", err)
			os.Exit(1)
		}
		if err := writeFileWithDir(*jsonOut, append(encoded, '\n')); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: write %s: %v\n", *jsonOut, err)
			os.Exit(1)
		}
	}
	if *chartsDir != "" {
		if _, err := bench.GenerateCharts(report, *chartsDir); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: generate charts: %v\n", err)
			os.Exit(1)
		}
	}
	if *scorecardOut != "" {
		chartsRel := "charts"
		if *chartsDir != "" {
			if rel, err := filepath.Rel(filepath.Dir(*scorecardOut), *chartsDir); err == nil && rel != "" {
				chartsRel = filepath.ToSlash(rel)
			}
		}
		sc := bench.RenderScorecard(report, bench.ScorecardOptions{
			ChartsRelDir: chartsRel,
			ISAAudit:     isaAudit,
		})
		if err := writeFileWithDir(*scorecardOut, []byte(sc)); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: write %s: %v\n", *scorecardOut, err)
			os.Exit(1)
		}
	}
	if *htmlOut != "" {
		htmlDoc, err := bench.RenderHTML(report, isaAudit)
		if err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: render HTML: %v\n", err)
			os.Exit(1)
		}
		if err := writeFileWithDir(*htmlOut, []byte(htmlDoc)); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: write %s: %v\n", *htmlOut, err)
			os.Exit(1)
		}
	}

	// Count hard failures vs checksum mismatches.
	mismatches := 0
	failures := 0
	for _, b := range report.Benchmarks {
		for _, c := range b.Compilers {
			switch c.Status {
			case "MISMATCH":
				mismatches++
			case "BUILD_FAIL", "RUN_FAIL":
				failures++
			}
		}
	}
	if mismatches > 0 {
		fmt.Fprintf(os.Stderr, "benchrun: %d compiler run(s) had checksum MISMATCH\n", mismatches)
		os.Exit(1)
	}
	if failures > 0 {
		fmt.Fprintf(os.Stderr, "benchrun: %d compiler run(s) failed to build or execute\n", failures)
		if !*allowPartial {
			os.Exit(1)
		}
	}
}

func writeFileWithDir(path string, data []byte) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}
