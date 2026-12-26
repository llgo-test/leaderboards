package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// BoardsRegistry is the single source of truth for external public leaderboards,
// self-hosted reference suites, and archived exclusions.
type BoardsRegistry struct {
	SchemaVersion      int                 `json:"schema_version"`
	CompilerRepo       string              `json:"compiler_repo"`
	ZeroHackPolicyDoc  string              `json:"zero_hack_policy_doc"`
	Boards             []Board             `json:"boards"`
	ArchivedExclusions []ArchivedExclusion `json:"archived_exclusions"`
}

// Board describes a single tracked external leaderboard or reference suite.
type Board struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Tier             string            `json:"tier"`
	Status           string            `json:"status"`
	UpstreamHost     string            `json:"upstream_host"`
	UpstreamRepo     string            `json:"upstream_repo"`
	UpstreamURL      string            `json:"upstream_url"`
	Category         string            `json:"category"`
	ZeroHackPolicy   bool              `json:"zero_hack_policy"`
	EntryDir         string            `json:"entry_dir"`
	PinnedVersions   map[string]string `json:"pinned_versions"`
	VerificationGate string            `json:"verification_gate"`
	PRURL            string            `json:"pr_url"`
	Notes            string            `json:"notes"`
}

// ArchivedExclusion records an inactive or closed leaderboard to avoid duplicate work.
type ArchivedExclusion struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	UpstreamRepo  string `json:"upstream_repo"`
	UpstreamURL   string `json:"upstream_url"`
	ExcludedSince string `json:"excluded_since"`
	Reason        string `json:"reason"`
}

// RoadmapRegistry holds the structured two-level progress checklist.
type RoadmapRegistry struct {
	SchemaVersion int               `json:"schema_version"`
	Categories    []RoadmapCategory `json:"categories"`
}

// RoadmapCategory is a top-level checklist group.
type RoadmapCategory struct {
	ID    string        `json:"id"`
	Title string        `json:"title"`
	Items []RoadmapItem `json:"items"`
}

// RoadmapItem is a single trackable deliverable inside a category.
type RoadmapItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
	Notes string `json:"notes"`
}

// ISARulesRegistry holds disassembly verification rules per benchmark and architecture.
type ISARulesRegistry struct {
	SchemaVersion int       `json:"schema_version"`
	Rules         []ISARule `json:"rules"`
}

// ISARule specifies symbol matching and per-architecture mnemonic expectations.
type ISARule struct {
	ID          string      `json:"id"`
	Benchmark   string      `json:"benchmark"`
	Feature     string      `json:"feature"`
	SymbolRegex string      `json:"symbol_regex"`
	AMD64       ISAArchRule `json:"amd64"`
	ARM64       ISAArchRule `json:"arm64"`
}

// ISAArchRule defines required and forbidden instruction patterns for one architecture.
type ISAArchRule struct {
	RequireAny []string `json:"require_any"`
	ForbidAny  []string `json:"forbid_any"`
	MinMatches int      `json:"min_matches"`
}

// CompilersRegistry defines all registered competitor compilers and toolchains.
type CompilersRegistry struct {
	SchemaVersion int           `json:"schema_version"`
	Compilers     []CompilerDef `json:"compilers"`
}

// CompilerDef describes a single competitor compiler or language toolchain.
type CompilerDef struct {
	ID            string            `json:"id"`
	DisplayName   string            `json:"display_name"`
	Family        string            `json:"family"`
	Language      string            `json:"language"`
	ColorHex      string            `json:"color_hex"`
	DetectBin     string            `json:"detect_bin"`
	EnvOverride   string            `json:"env_override,omitempty"`
	VersionArgs   []string          `json:"version_args"`
	SourceKey     string            `json:"source_key"`
	BuildMode     string            `json:"build_mode"`
	NativeCmd     []string          `json:"native_cmd,omitempty"`
	WasmCmd       []string          `json:"wasm_cmd,omitempty"`
	Env           map[string]string `json:"env,omitempty"`
	WasmEnv       map[string]string `json:"wasm_env,omitempty"`
	WasmSupported bool              `json:"wasm_supported"`
	InstallRecipe string            `json:"install_recipe,omitempty"`
	Homepage      string            `json:"homepage,omitempty"`
	Notes         string            `json:"notes,omitempty"`
}

func loadJSONFile(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}

// LoadBoards reads registry/boards.json under root.
func LoadBoards(root string) (*BoardsRegistry, error) {
	var reg BoardsRegistry
	if err := loadJSONFile(filepath.Join(root, "registry", "boards.json"), &reg); err != nil {
		return nil, err
	}
	return &reg, nil
}

// LoadRoadmap reads registry/roadmap.json under root.
func LoadRoadmap(root string) (*RoadmapRegistry, error) {
	var reg RoadmapRegistry
	if err := loadJSONFile(filepath.Join(root, "registry", "roadmap.json"), &reg); err != nil {
		return nil, err
	}
	return &reg, nil
}

// LoadISARules reads registry/isa-rules.json under root.
func LoadISARules(root string) (*ISARulesRegistry, error) {
	var reg ISARulesRegistry
	if err := loadJSONFile(filepath.Join(root, "registry", "isa-rules.json"), &reg); err != nil {
		return nil, err
	}
	return &reg, nil
}

// LoadISARulesFromPath reads an ISA rules JSON file from an explicit path.
func LoadISARulesFromPath(path string) (*ISARulesRegistry, error) {
	var reg ISARulesRegistry
	if err := loadJSONFile(path, &reg); err != nil {
		return nil, err
	}
	return &reg, nil
}

// LoadCompilers reads registry/compilers.json under root.
func LoadCompilers(root string) (*CompilersRegistry, error) {
	return LoadCompilersFromPath(filepath.Join(root, "registry", "compilers.json"))
}

// LoadCompilersFromPath reads a compilers registry JSON file from an explicit path.
func LoadCompilersFromPath(path string) (*CompilersRegistry, error) {
	var reg CompilersRegistry
	if err := loadJSONFile(path, &reg); err != nil {
		return nil, err
	}
	return &reg, nil
}
