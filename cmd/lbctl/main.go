package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xgo-dev/llgo-leaderboards/internal/registry"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	args := os.Args[2:]
	switch sub {
	case "validate":
		os.Exit(runValidate(args))
	case "sync-readme":
		os.Exit(runSyncReadme(args))
	case "monitor":
		os.Exit(runMonitor(args))
	case "pr-status":
		os.Exit(runPRStatus(args))
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", sub)
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, "usage: lbctl <validate|sync-readme|monitor|pr-status> [flags]\n")
	fmt.Fprintf(os.Stderr, "  validate     [--root .]\n")
	fmt.Fprintf(os.Stderr, "  sync-readme  [--root .] [--check]\n")
	fmt.Fprintf(os.Stderr, "  monitor      [--root .] [--json-out path] [--fail-on-action-needed]\n")
	fmt.Fprintf(os.Stderr, "  pr-status    [--repo xgo-dev/llgo] [--issue 3465] [--markdown] [--json] [--out path] [--watch 5m]\n")
}

func runValidate(args []string) int {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	root := fs.String("root", ".", "repository root directory")
	_ = fs.Parse(args)

	errs := registry.ValidateAll(*root)
	if len(errs) > 0 {
		fmt.Fprintf(os.Stderr, "lbctl validate: FAILED (%d issues)\n", len(errs))
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "  - %s\n", e)
		}
		return 1
	}
	fmt.Println("lbctl validate: OK")
	return 0
}

func runSyncReadme(args []string) int {
	fs := flag.NewFlagSet("sync-readme", flag.ExitOnError)
	root := fs.String("root", ".", "repository root directory")
	check := fs.Bool("check", false, "verify README.md is up to date without writing")
	_ = fs.Parse(args)

	changed, err := registry.SyncReadme(*root, *check)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lbctl sync-readme: error: %v\n", err)
		return 1
	}
	if *check {
		if changed {
			fmt.Fprintln(os.Stderr, "lbctl sync-readme: DRIFT detected; run `go run ./cmd/lbctl sync-readme`")
			return 1
		}
		fmt.Println("lbctl sync-readme --check: OK")
		return 0
	}
	if changed {
		fmt.Println("lbctl sync-readme: updated README.md")
	} else {
		fmt.Println("lbctl sync-readme: README.md already up to date")
	}
	return 0
}

func runMonitor(args []string) int {
	fs := flag.NewFlagSet("monitor", flag.ExitOnError)
	root := fs.String("root", ".", "repository root directory")
	jsonOut := fs.String("json-out", "", "optional path to write JSON report")
	failOnAction := fs.Bool("fail-on-action-needed", false, "exit non-zero if any board needs action")
	_ = fs.Parse(args)

	report, err := registry.RunMonitor(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lbctl monitor: error: %v\n", err)
		return 1
	}
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "lbctl monitor: encode report: %v\n", err)
		return 1
	}
	if *jsonOut != "" {
		if err := os.WriteFile(*jsonOut, append(encoded, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "lbctl monitor: write %s: %v\n", *jsonOut, err)
			return 1
		}
	}

	fmt.Printf("lbctl monitor: checked=%s gh=%v compiler=%s latest=%s action_needed=%d\n",
		report.CheckedAt, report.GHAvailable, report.CompilerRepo, report.LatestCompilerTag, report.ActionNeededCount)
	for _, b := range report.BoardStatuses {
		fmt.Printf("  - %-32s status=%-9s archived=%-5v pin_drift=%-5v action=%v\n",
			b.ID, b.Status, b.Archived, b.PinDrift, b.ActionNeeded)
		for _, r := range b.Reasons {
			fmt.Printf("      reason: %s\n", r)
		}
	}
	for _, w := range report.Warnings {
		fmt.Printf("  warning: %s\n", w)
	}
	if *failOnAction && report.ActionNeededCount > 0 {
		return 1
	}
	return 0
}

func runPRStatus(args []string) int {
	fs := flag.NewFlagSet("pr-status", flag.ExitOnError)
	repo := fs.String("repo", "xgo-dev/llgo", "GitHub repository in owner/name form")
	base := fs.String("base", "", "optional base branch filter (e.g. dev)")
	issue := fs.Int("issue", 3465, "tracking issue number to audit for merged PR reflection (0 disables)")
	openLimit := fs.Int("limit", 50, "maximum number of open PRs to fetch")
	mergedLimit := fs.Int("merged-limit", 20, "number of recently merged PRs to check against tracking issue")
	asMarkdown := fs.Bool("markdown", false, "render output as GitHub-flavored Markdown")
	asJSON := fs.Bool("json", false, "render output as structured JSON")
	outPath := fs.String("out", "", "optional file path to write rendered output")
	watch := fs.Duration("watch", 0, "optional polling interval (e.g. 5m) for periodic refresh")
	_ = fs.Parse(args)

	opts := registry.PRStatusOptions{
		Repo:        *repo,
		BaseBranch:  *base,
		IssueNumber: *issue,
		OpenLimit:   *openLimit,
		MergedLimit: *mergedLimit,
	}

	runOnce := func() int {
		rep, err := registry.FetchPRStatus(opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "lbctl pr-status: error: %v\n", err)
			return 1
		}
		var output string
		switch {
		case *asJSON:
			encoded, err := json.MarshalIndent(rep, "", "  ")
			if err != nil {
				fmt.Fprintf(os.Stderr, "lbctl pr-status: encode JSON: %v\n", err)
				return 1
			}
			output = string(encoded) + "\n"
		case *asMarkdown:
			output = registry.RenderPRStatusMarkdown(rep)
		default:
			output = registry.RenderPRStatusText(rep)
		}
		if *outPath != "" {
			if err := os.WriteFile(*outPath, []byte(output), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "lbctl pr-status: write %s: %v\n", *outPath, err)
				return 1
			}
		}
		fmt.Print(output)
		return 0
	}

	code := runOnce()
	if *watch <= 0 {
		return code
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(*watch)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
			fmt.Println()
			_ = runOnce()
		}
	}
}
