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
