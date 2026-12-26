package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupValidFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}

	mustWrite("registry/boards.json", `{
  "schema_version": 1,
  "compiler_repo": "xgo-dev/llgo",
  "zero_hack_policy_doc": "Idiomatic code only.",
  "boards": [
    {
      "id": "demo-board",
      "name": "Demo Board",
      "tier": "T1",
      "status": "ready",
      "upstream_host": "github",
      "upstream_repo": "org/demo",
      "upstream_url": "https://github.com/org/demo",
      "category": "compute",
      "zero_hack_policy": true,
      "entry_dir": "entries/demo-board",
      "pinned_versions": {"llgo": "v0.12.0"},
      "verification_gate": "checksum match",
      "pr_url": "",
      "notes": "demo"
    }
  ],
  "archived_exclusions": [
    {
      "id": "old-board",
      "name": "Old Board",
      "upstream_repo": "org/old",
      "upstream_url": "https://github.com/org/old",
      "excluded_since": "2026-01-01",
      "reason": "archived"
    }
  ]
}`)
	mustWrite("entries/demo-board/README.md", "# Demo entry\n")

	mustWrite("registry/roadmap.json", `{
  "schema_version": 1,
  "categories": [
    {
      "id": "cat1",
      "title": "1. Core",
      "items": [
        {"id": "item-a", "title": "Build CLI", "done": true, "notes": "ok"},
        {"id": "item-b", "title": "Submit PR", "done": false, "notes": "next"}
      ]
    }
  ]
}`)

	mustWrite("registry/isa-rules.json", `{
  "schema_version": 1,
  "rules": [
    {
      "id": "fma-rule",
      "benchmark": "hw_crypto_bits",
      "feature": "FMA",
      "symbol_regex": "hwFMALoop",
      "amd64": {"require_any": ["\\bvfmadd"], "forbid_any": ["math\\.FMA"], "min_matches": 1},
      "arm64": {"require_any": ["\\bfmadd\\b"], "forbid_any": ["math\\.FMA"], "min_matches": 1}
    }
  ]
}`)

	mustWrite("registry/compilers.json", `{
  "schema_version": 1,
  "compilers": [
    {
      "id": "go",
      "display_name": "Go (gc)",
      "family": "go",
      "language": "Go",
      "color_hex": "#00ADD8",
      "detect_bin": "go",
      "version_args": ["version"],
      "source_key": "go_dir",
      "build_mode": "go",
      "wasm_supported": true
    },
    {
      "id": "llgo",
      "display_name": "LLGo (-O2)",
      "family": "go",
      "language": "Go",
      "color_hex": "#2563EB",
      "detect_bin": "llgo",
      "env_override": "LLGO_BIN",
      "version_args": ["version"],
      "source_key": "go_dir",
      "build_mode": "llgo",
      "wasm_supported": true
    },
    {
      "id": "mojo",
      "display_name": "Mojo",
      "family": "systems",
      "language": "Mojo",
      "color_hex": "#E11D48",
      "detect_bin": "mojo",
      "version_args": ["--version"],
      "source_key": "sources:mojo",
      "build_mode": "template",
      "native_cmd": ["{bin}", "build", "{src}", "-o", "{out}"],
      "wasm_supported": false
    }
  ]
}`)

	mustWrite("README.md", "# Title\n\n<!-- BEGIN:BOARDS -->\n<!-- END:BOARDS -->\n\n<!-- BEGIN:ROADMAP -->\n<!-- END:ROADMAP -->\n")
	return dir
}

func TestValidateAllPass(t *testing.T) {
	dir := setupValidFixture(t)
	if errs := ValidateAll(dir); len(errs) != 0 {
		t.Fatalf("expected no validation errors, got: %v", errs)
	}
}

func TestValidateRejectsZeroHackFalse(t *testing.T) {
	dir := setupValidFixture(t)
	p := filepath.Join(dir, "registry", "boards.json")
	raw, _ := os.ReadFile(p)
	updated := strings.Replace(string(raw), `"zero_hack_policy": true`, `"zero_hack_policy": false`, 1)
	_ = os.WriteFile(p, []byte(updated), 0o644)

	errs := ValidateAll(dir)
	if !containsSubstr(errs, "zero_hack_policy must be true") {
		t.Fatalf("expected zero_hack_policy failure, got: %v", errs)
	}
}

func TestValidateRejectsSubmittedWithoutPRURL(t *testing.T) {
	dir := setupValidFixture(t)
	p := filepath.Join(dir, "registry", "boards.json")
	raw, _ := os.ReadFile(p)
	updated := strings.Replace(string(raw), `"status": "ready"`, `"status": "submitted"`, 1)
	_ = os.WriteFile(p, []byte(updated), 0o644)

	errs := ValidateAll(dir)
	if !containsSubstr(errs, "pr_url is required") {
		t.Fatalf("expected pr_url failure, got: %v", errs)
	}
}

func TestValidateRejectsMissingEntryDir(t *testing.T) {
	dir := setupValidFixture(t)
	_ = os.RemoveAll(filepath.Join(dir, "entries", "demo-board"))

	errs := ValidateAll(dir)
	if !containsSubstr(errs, "entry_dir") {
		t.Fatalf("expected missing entry_dir failure, got: %v", errs)
	}
}

func TestValidateFirewallAndNoPython(t *testing.T) {
	dir := setupValidFixture(t)
	leakedPath := "/" + "Users/alice/secret"
	_ = os.WriteFile(filepath.Join(dir, "entries", "demo-board", "leak.txt"), []byte("path="+leakedPath), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "helper.py"), []byte("print(1)\n"), 0o644)

	errs := ValidateAll(dir)
	if !containsSubstr(errs, "firewall leak") {
		t.Fatalf("expected firewall leak error, got: %v", errs)
	}
	if !containsSubstr(errs, "Python file forbidden") {
		t.Fatalf("expected Python policy error, got: %v", errs)
	}
}

func TestSyncReadmeAndCheckDrift(t *testing.T) {
	dir := setupValidFixture(t)

	// Initially out of sync.
	drift, err := SyncReadme(dir, true)
	if err != nil {
		t.Fatalf("sync check error: %v", err)
	}
	if !drift {
		t.Fatalf("expected drift before initial sync")
	}

	// Apply sync.
	changed, err := SyncReadme(dir, false)
	if err != nil || !changed {
		t.Fatalf("expected README update, changed=%v err=%v", changed, err)
	}

	// Now check should report clean.
	drift, err = SyncReadme(dir, true)
	if err != nil || drift {
		t.Fatalf("expected zero drift after sync, drift=%v err=%v", drift, err)
	}

	content, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	text := string(content)
	if !strings.Contains(text, "Demo Board") || !strings.Contains(text, "- [x] Build CLI") || !strings.Contains(text, "- [ ] Submit PR") {
		t.Fatalf("synced README missing expected rendered content:\n%s", text)
	}
}

func containsSubstr(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func TestLoadAndValidateCompilersRegistry(t *testing.T) {
	dir := setupValidFixture(t)
	reg, err := LoadCompilers(dir)
	if err != nil {
		t.Fatalf("LoadCompilers error: %v", err)
	}
	if len(reg.Compilers) != 3 {
		t.Fatalf("len(Compilers) = %d, want 3", len(reg.Compilers))
	}

	// Corrupt color_hex and family and ensure validation catches both.
	p := filepath.Join(dir, "registry", "compilers.json")
	raw, _ := os.ReadFile(p)
	bad := strings.Replace(string(raw), `"#00ADD8"`, `"not-a-color"`, 1)
	bad = strings.Replace(bad, `"systems"`, `"invalid-family"`, 1)
	_ = os.WriteFile(p, []byte(bad), 0o644)

	errs := ValidateAll(dir)
	if !containsSubstr(errs, "invalid color_hex") {
		t.Fatalf("expected invalid color_hex error, got: %v", errs)
	}
	if !containsSubstr(errs, "invalid family") {
		t.Fatalf("expected invalid family error, got: %v", errs)
	}
}

func TestValidateTemplateRequiresNativeCmd(t *testing.T) {
	dir := setupValidFixture(t)
	p := filepath.Join(dir, "registry", "compilers.json")
	raw, _ := os.ReadFile(p)
	bad := strings.Replace(string(raw), `["{bin}", "build", "{src}", "-o", "{out}"]`, `[]`, 1)
	_ = os.WriteFile(p, []byte(bad), 0o644)

	errs := ValidateAll(dir)
	if !containsSubstr(errs, "requires non-empty native_cmd") {
		t.Fatalf("expected template native_cmd error, got: %v", errs)
	}
}

func TestSummarizeChecksDeduplication(t *testing.T) {
	raw := []RawCheckItem{
		// Older cancelled run superseded by newer success run of same name.
		{Typename: "CheckRun", Name: "NewGen CI (macOS)", Status: "COMPLETED", Conclusion: "CANCELLED", StartedAt: "2026-12-26T04:00:00Z", CompletedAt: "2026-12-26T04:01:00Z"},
		{Typename: "CheckRun", Name: "NewGen CI (macOS)", Status: "COMPLETED", Conclusion: "SUCCESS", StartedAt: "2026-12-26T04:02:00Z", CompletedAt: "2026-12-26T04:05:00Z"},
		{Typename: "CheckRun", Name: "codecov/patch", Status: "COMPLETED", Conclusion: "FAILURE", StartedAt: "2026-12-26T04:02:00Z", CompletedAt: "2026-12-26T04:06:00Z"},
		{Typename: "CheckRun", Name: "Lean4 proofs", Status: "IN_PROGRESS", Conclusion: "", StartedAt: "2026-12-26T04:03:00Z"},
		{Typename: "StatusContext", Context: "legacy-bot", State: "SUCCESS"},
	}
	sum := SummarizeChecks(raw)
	if sum.Total != 4 || sum.Pass != 2 || sum.Fail != 1 || sum.Pending != 1 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
	if len(sum.Failing) != 1 || sum.Failing[0] != "codecov/patch" {
		t.Fatalf("unexpected failing checks: %v", sum.Failing)
	}
}

func TestEvaluateTrackingIssueSyncAndFormatting(t *testing.T) {
	corpus := "Roadmap checklist:\n- [x] Landed in #3410 and https://github.com/xgo-dev/llgo/pull/3422\n- [ ] Pending #34101\n"
	recent := []MergedPRSync{
		{Number: 3410, Title: "Merged A", MergedAt: "2026-12-25T10:00:00Z"},
		{Number: 3422, Title: "Merged B", MergedAt: "2026-12-25T12:00:00Z"},
		{Number: 341, Title: "Prefix should not false-match 3410", MergedAt: "2026-12-25T08:00:00Z"},
		{Number: 3468, Title: "Not yet in tracking issue", MergedAt: "2026-12-26T01:00:00Z"},
	}

	sync := EvaluateTrackingIssueSync(3465, "LLGo Feature Roadmap", "OPEN", "https://github.com/xgo-dev/llgo/issues/3465", corpus, recent)
	if sync.CheckedPRs != 4 || sync.Reflected != 2 || sync.Missing != 2 {
		t.Fatalf("unexpected sync summary: %+v", sync)
	}
	if sync.RecentPRs[2].ReflectedInIssue {
		t.Fatalf("PR #341 must not false-match #3410")
	}

	rep := &PRStatusReport{
		CheckedAt:   "2026-12-26T06:00:00Z",
		Repo:        "xgo-dev/llgo",
		GHAvailable: true,
		OpenCount:   1,
		OpenPRs: []OpenPRStatus{
			{
				Number:            3471,
				Title:             "fix: review followups",
				HeadBranch:        "fix/followups",
				MergeState:        "UNSTABLE",
				Checks:            CheckSummary{Total: 6, Pass: 5, Fail: 1, Pending: 0, Failing: []string{"codecov/patch"}},
				UnresolvedThreads: 2,
				TotalThreads:      5,
			},
		},
		TrackingIssue: &sync,
	}

	txt := RenderPRStatusText(rep)
	if !strings.Contains(txt, "#3471") || !strings.Contains(txt, "codecov/patch") || !strings.Contains(txt, "MISSING #3468") {
		t.Fatalf("unexpected text output:\n%s", txt)
	}
	md := RenderPRStatusMarkdown(rep)
	if !strings.Contains(md, "| PR | Title |") || !strings.Contains(md, "Tracking Issue #3465 Sync Check") || !strings.Contains(md, "#3468") {
		t.Fatalf("unexpected markdown output:\n%s", md)
	}
}
