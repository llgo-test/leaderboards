package registry

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	validTiers = map[string]bool{
		"T1":  true,
		"T2":  true,
		"REF": true,
	}
	validStatuses = map[string]bool{
		"planned":   true,
		"ready":     true,
		"submitted": true,
		"merged":    true,
	}
	validHosts = map[string]bool{
		"github": true,
		"gitlab": true,
		"other":  true,
	}
	validCompilerFamilies = map[string]bool{
		"go":       true,
		"systems":  true,
		"verified": true,
	}
	validBuildModes = map[string]bool{
		"go":       true,
		"llgo":     true,
		"llgo-o3":  true,
		"gantry":   true,
		"marmot":   true,
		"tinygo":   true,
		"gccgo":    true,
		"clang":    true,
		"clang++":  true,
		"carve":    true,
		"rustc":    true,
		"zig":      true,
		"blood":    true,
		"ichor":    true,
		"taut":     true,
		"template": true,
	}
	hexColorRegex = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
)

// ValidateAll validates all registries, referenced entry directories, and firewall rules.
func ValidateAll(root string) []string {
	var errs []string

	boards, err := LoadBoards(root)
	if err != nil {
		errs = append(errs, err.Error())
	} else {
		errs = append(errs, validateBoards(root, boards)...)
	}

	roadmap, err := LoadRoadmap(root)
	if err != nil {
		errs = append(errs, err.Error())
	} else {
		errs = append(errs, validateRoadmap(roadmap)...)
	}

	isaRules, err := LoadISARules(root)
	if err != nil {
		errs = append(errs, err.Error())
	} else {
		errs = append(errs, validateISARules(isaRules)...)
	}

	compilers, err := LoadCompilers(root)
	if err != nil {
		errs = append(errs, err.Error())
	} else {
		errs = append(errs, validateCompilers(compilers)...)
	}

	errs = append(errs, scanFirewallAndPolicy(root)...)
	return errs
}

func validateBoards(root string, reg *BoardsRegistry) []string {
	var errs []string
	if reg.SchemaVersion != 1 {
		errs = append(errs, fmt.Sprintf("boards.json: unsupported schema_version %d (want 1)", reg.SchemaVersion))
	}
	if strings.TrimSpace(reg.CompilerRepo) == "" {
		errs = append(errs, "boards.json: compiler_repo must be non-empty")
	}
	if len(reg.Boards) == 0 {
		errs = append(errs, "boards.json: boards list must be non-empty")
	}

	seen := make(map[string]bool)
	for i, b := range reg.Boards {
		prefix := fmt.Sprintf("boards.json: boards[%d] (%s)", i, b.ID)
		if strings.TrimSpace(b.ID) == "" {
			errs = append(errs, prefix+": id must be non-empty")
		} else if seen[b.ID] {
			errs = append(errs, prefix+": duplicate board id")
		} else {
			seen[b.ID] = true
		}
		if strings.TrimSpace(b.Name) == "" {
			errs = append(errs, prefix+": name must be non-empty")
		}
		if !validTiers[b.Tier] {
			errs = append(errs, fmt.Sprintf("%s: invalid tier %q", prefix, b.Tier))
		}
		if !validStatuses[b.Status] {
			errs = append(errs, fmt.Sprintf("%s: invalid status %q", prefix, b.Status))
		}
		if !validHosts[b.UpstreamHost] {
			errs = append(errs, fmt.Sprintf("%s: invalid upstream_host %q", prefix, b.UpstreamHost))
		}
		if strings.TrimSpace(b.UpstreamRepo) == "" || strings.TrimSpace(b.UpstreamURL) == "" {
			errs = append(errs, prefix+": upstream_repo and upstream_url must be non-empty")
		}
		if !b.ZeroHackPolicy {
			errs = append(errs, prefix+": zero_hack_policy must be true")
		}
		if strings.TrimSpace(b.VerificationGate) == "" {
			errs = append(errs, prefix+": verification_gate must be non-empty")
		}
		if (b.Status == "submitted" || b.Status == "merged") && strings.TrimSpace(b.PRURL) == "" {
			errs = append(errs, prefix+": pr_url is required when status is submitted or merged")
		}
		if b.Status == "ready" || b.Status == "submitted" || b.Status == "merged" {
			if strings.TrimSpace(b.EntryDir) == "" {
				errs = append(errs, prefix+": entry_dir is required when status is ready/submitted/merged")
			}
		}
		if strings.TrimSpace(b.EntryDir) != "" {
			errs = append(errs, validateEntryDir(root, prefix, b.EntryDir)...)
		}
	}

	exclSeen := make(map[string]bool)
	for i, ex := range reg.ArchivedExclusions {
		prefix := fmt.Sprintf("boards.json: archived_exclusions[%d] (%s)", i, ex.ID)
		if strings.TrimSpace(ex.ID) == "" {
			errs = append(errs, prefix+": id must be non-empty")
		} else if exclSeen[ex.ID] {
			errs = append(errs, prefix+": duplicate exclusion id")
		} else {
			exclSeen[ex.ID] = true
		}
		if strings.TrimSpace(ex.Name) == "" || strings.TrimSpace(ex.Reason) == "" {
			errs = append(errs, prefix+": name and reason must be non-empty")
		}
	}
	return errs
}

func validateEntryDir(root, prefix, relDir string) []string {
	var errs []string
	if filepath.IsAbs(relDir) || strings.HasPrefix(relDir, "..") {
		return []string{fmt.Sprintf("%s: entry_dir %q must be a repo-relative path", prefix, relDir)}
	}
	fullDir := filepath.Join(root, filepath.FromSlash(relDir))
	info, err := os.Stat(fullDir)
	if err != nil {
		return []string{fmt.Sprintf("%s: entry_dir %q missing: %v", prefix, relDir, err)}
	}
	if !info.IsDir() {
		return []string{fmt.Sprintf("%s: entry_dir %q is not a directory", prefix, relDir)}
	}
	entries, err := os.ReadDir(fullDir)
	if err != nil {
		return []string{fmt.Sprintf("%s: read entry_dir %q: %v", prefix, relDir, err)}
	}
	fileCount := 0
	for _, e := range entries {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			fileCount++
		}
	}
	if fileCount == 0 {
		errs = append(errs, fmt.Sprintf("%s: entry_dir %q contains no files", prefix, relDir))
	}
	return errs
}

func validateRoadmap(reg *RoadmapRegistry) []string {
	var errs []string
	if reg.SchemaVersion != 1 {
		errs = append(errs, fmt.Sprintf("roadmap.json: unsupported schema_version %d (want 1)", reg.SchemaVersion))
	}
	if len(reg.Categories) == 0 {
		errs = append(errs, "roadmap.json: categories must be non-empty")
	}
	catSeen := make(map[string]bool)
	itemSeen := make(map[string]bool)
	for i, cat := range reg.Categories {
		prefix := fmt.Sprintf("roadmap.json: categories[%d] (%s)", i, cat.ID)
		if strings.TrimSpace(cat.ID) == "" || strings.TrimSpace(cat.Title) == "" {
			errs = append(errs, prefix+": id and title must be non-empty")
		} else if catSeen[cat.ID] {
			errs = append(errs, prefix+": duplicate category id")
		} else {
			catSeen[cat.ID] = true
		}
		if len(cat.Items) == 0 {
			errs = append(errs, prefix+": category must have at least one item")
		}
		for j, item := range cat.Items {
			iprefix := fmt.Sprintf("%s.items[%d] (%s)", prefix, j, item.ID)
			if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Title) == "" {
				errs = append(errs, iprefix+": id and title must be non-empty")
			} else if itemSeen[item.ID] {
				errs = append(errs, iprefix+": duplicate item id")
			} else {
				itemSeen[item.ID] = true
			}
		}
	}
	return errs
}

func validateISARules(reg *ISARulesRegistry) []string {
	var errs []string
	if reg.SchemaVersion != 1 {
		errs = append(errs, fmt.Sprintf("isa-rules.json: unsupported schema_version %d (want 1)", reg.SchemaVersion))
	}
	if len(reg.Rules) == 0 {
		errs = append(errs, "isa-rules.json: rules must be non-empty")
	}
	seen := make(map[string]bool)
	for i, r := range reg.Rules {
		prefix := fmt.Sprintf("isa-rules.json: rules[%d] (%s)", i, r.ID)
		if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Benchmark) == "" {
			errs = append(errs, prefix+": id and benchmark must be non-empty")
		} else if seen[r.ID] {
			errs = append(errs, prefix+": duplicate rule id")
		} else {
			seen[r.ID] = true
		}
		if _, err := regexp.Compile(r.SymbolRegex); err != nil || strings.TrimSpace(r.SymbolRegex) == "" {
			errs = append(errs, fmt.Sprintf("%s: invalid symbol_regex %q: %v", prefix, r.SymbolRegex, err))
		}
		errs = append(errs, validateISAArchRule(prefix+".amd64", r.AMD64)...)
		errs = append(errs, validateISAArchRule(prefix+".arm64", r.ARM64)...)
	}
	return errs
}

func validateISAArchRule(prefix string, arch ISAArchRule) []string {
	var errs []string
	if len(arch.RequireAny) == 0 {
		errs = append(errs, prefix+": require_any must be non-empty")
	}
	for _, pat := range arch.RequireAny {
		if _, err := regexp.Compile(pat); err != nil {
			errs = append(errs, fmt.Sprintf("%s: invalid require_any regex %q: %v", prefix, pat, err))
		}
	}
	for _, pat := range arch.ForbidAny {
		if _, err := regexp.Compile(pat); err != nil {
			errs = append(errs, fmt.Sprintf("%s: invalid forbid_any regex %q: %v", prefix, pat, err))
		}
	}
	return errs
}

func validateCompilers(reg *CompilersRegistry) []string {
	var errs []string
	if reg.SchemaVersion != 1 {
		errs = append(errs, fmt.Sprintf("compilers.json: unsupported schema_version %d (want 1)", reg.SchemaVersion))
	}
	if len(reg.Compilers) == 0 {
		errs = append(errs, "compilers.json: compilers list must be non-empty")
	}
	seen := make(map[string]bool)
	for i, c := range reg.Compilers {
		prefix := fmt.Sprintf("compilers.json: compilers[%d] (%s)", i, c.ID)
		if strings.TrimSpace(c.ID) == "" {
			errs = append(errs, prefix+": id must be non-empty")
		} else if seen[c.ID] {
			errs = append(errs, prefix+": duplicate compiler id")
		} else {
			seen[c.ID] = true
		}
		if strings.TrimSpace(c.DisplayName) == "" {
			errs = append(errs, prefix+": display_name must be non-empty")
		}
		if !validCompilerFamilies[c.Family] {
			errs = append(errs, fmt.Sprintf("%s: invalid family %q", prefix, c.Family))
		}
		if strings.TrimSpace(c.Language) == "" {
			errs = append(errs, prefix+": language must be non-empty")
		}
		if !hexColorRegex.MatchString(c.ColorHex) {
			errs = append(errs, fmt.Sprintf("%s: invalid color_hex %q (want #RRGGBB)", prefix, c.ColorHex))
		}
		if strings.TrimSpace(c.DetectBin) == "" {
			errs = append(errs, prefix+": detect_bin must be non-empty")
		}
		if strings.TrimSpace(c.SourceKey) == "" {
			errs = append(errs, prefix+": source_key must be non-empty")
		}
		if !validBuildModes[c.BuildMode] {
			errs = append(errs, fmt.Sprintf("%s: invalid build_mode %q", prefix, c.BuildMode))
		}
		if c.BuildMode == "template" && len(c.NativeCmd) == 0 {
			errs = append(errs, prefix+": template build_mode requires non-empty native_cmd")
		}
	}
	return errs
}

// forbiddenTokens are constructed dynamically so this source file never triggers itself.
func forbiddenFirewallTokens() []struct {
	label string
	token string
} {
	return []struct {
		label string
		token string
	}{
		{label: "macOS home path", token: "/" + "Users/"},
		{label: "Linux home path", token: "/" + "home/"},
		{label: "Windows home path", token: "C:" + "\\Users\\"},
		{label: "GitHub classic token", token: "gh" + "p_"},
		{label: "GitHub fine-grained token", token: "github_" + "pat_"},
		{label: "GitHub OAuth token", token: "gh" + "o_"},
	}
}

func scanFirewallAndPolicy(root string) []string {
	var errs []string
	tokens := forbiddenFirewallTokens()
	skipDirs := map[string]bool{
		".git":        true,
		".bench-bins": true,
		"bin":         true,
		"build":       true,
		"dist":        true,
		"tmp":         true,
	}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Sprintf("walk %s: %v", path, walkErr))
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if skipDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		relSlash := filepath.ToSlash(rel)

		// Enforce zero Python policy.
		if strings.HasSuffix(strings.ToLower(name), ".py") {
			errs = append(errs, fmt.Sprintf("policy violation: Python file forbidden: %s", relSlash))
			return nil
		}

		// Skip binary or large files (> 1 MiB) during text scan.
		info, err := d.Info()
		if err != nil || info.Size() > 1<<20 {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		// Skip files containing NUL bytes (compiled binaries).
		for _, b := range raw {
			if b == 0 {
				return nil
			}
		}
		text := string(raw)
		for _, tok := range tokens {
			if strings.Contains(text, tok.token) {
				errs = append(errs, fmt.Sprintf("firewall leak (%s) in %s", tok.label, relSlash))
			}
		}
		return nil
	})
	if err != nil {
		errs = append(errs, fmt.Sprintf("walk repo root: %v", err))
	}
	return errs
}
