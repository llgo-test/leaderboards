package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/xgo-dev/llgo-leaderboards/internal/bench"
)

func main() {
	root := flag.String("root", ".", "repository root directory")
	arena := flag.String("arena", "all", "comma-separated benchmark IDs or dimensions (or 'all')")
	compilersFlag := flag.String("compilers", "", "comma-separated compilers (go,llgo,llgo-o3,clang,clang++,rustc,zig); default auto-detect")
	llgoBin := flag.String("llgo-bin", "", "path to llgo compiler binary")
	runs := flag.Int("runs", 5, "measured interleaved iterations per benchmark")
	warmup := flag.Int("warmup", 1, "warmup iterations per benchmark")
	quick := flag.Bool("quick", false, "enable quick smoke-test sizing")
	keepBins := flag.String("keep-bins", "", "directory to preserve unstripped binaries for isa-audit")
	jsonOut := flag.String("json-out", "", "optional path to write structured JSON report")
	mdOut := flag.String("md-out", "", "optional path to write Markdown report")
	flag.Parse()

	var compilers []string
	if strings.TrimSpace(*compilersFlag) != "" {
		for _, c := range strings.Split(*compilersFlag, ",") {
			if t := strings.TrimSpace(c); t != "" {
				compilers = append(compilers, t)
			}
		}
	}

	cfg := bench.Config{
		Root:      *root,
		Arena:     *arena,
		Compilers: compilers,
		LLGoBin:   *llgoBin,
		Runs:      *runs,
		Warmup:    *warmup,
		Quick:     *quick,
		KeepBins:  *keepBins,
	}

	report, err := bench.RunSuite(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "benchrun: %v\n", err)
		os.Exit(1)
	}

	md := bench.RenderMarkdown(report)
	fmt.Print(md)

	if *mdOut != "" {
		if err := os.WriteFile(*mdOut, []byte(md), 0o644); err != nil {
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
		if err := os.WriteFile(*jsonOut, append(encoded, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "benchrun: write %s: %v\n", *jsonOut, err)
			os.Exit(1)
		}
	}

	// Exit non-zero if any compiler had a checksum mismatch or failure.
	failures := 0
	for _, b := range report.Benchmarks {
		for _, c := range b.Compilers {
			if c.Status == "MISMATCH" || c.Status == "BUILD_FAIL" || c.Status == "RUN_FAIL" {
				failures++
			}
		}
	}
	if failures > 0 {
		fmt.Fprintf(os.Stderr, "benchrun: %d compiler run(s) failed or mismatched checksum\n", failures)
		os.Exit(1)
	}
}
