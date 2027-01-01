package bench

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/llgo-test/leaderboards/internal/registry"
)

type resolvedCompiler struct {
	Def       registry.CompilerDef
	Available bool
	BinPath   string
	Version   string
}

func defaultCompilerDefs() []registry.CompilerDef {
	return []registry.CompilerDef{
		{ID: "go", DisplayName: "Go (gc)", Family: "go", Language: "Go", ColorHex: "#00ADD8", DetectBin: "go", EnvOverride: "GO_BIN", VersionArgs: []string{"version"}, SourceKey: "go_dir", BuildMode: "go", WasmSupported: true},
		{ID: "llgo", DisplayName: "LLGo (-O2)", Family: "go", Language: "Go", ColorHex: "#2563EB", DetectBin: "llgo", EnvOverride: "LLGO_BIN", VersionArgs: []string{"version"}, SourceKey: "go_dir", BuildMode: "llgo", WasmSupported: true},
		{ID: "llgo-o3", DisplayName: "LLGo (-O3)", Family: "go", Language: "Go", ColorHex: "#1D4ED8", DetectBin: "llgo", EnvOverride: "LLGO_BIN", VersionArgs: []string{"version"}, SourceKey: "go_dir", BuildMode: "llgo-o3", WasmSupported: true},
		{ID: "gantry", DisplayName: "Gantry (-O3)", Family: "go", Language: "Go", ColorHex: "#10B981", DetectBin: "gantry", EnvOverride: "GANTRY_BIN", VersionArgs: []string{"version"}, SourceKey: "go_dir", BuildMode: "gantry", WasmSupported: false},
		{ID: "marmot", DisplayName: "Marmot (MLIR)", Family: "go", Language: "Go", ColorHex: "#D97706", DetectBin: "marmot", EnvOverride: "MARMOT_BIN", VersionArgs: []string{"version"}, SourceKey: "go_dir", BuildMode: "marmot", WasmSupported: true},
		{ID: "tinygo", DisplayName: "TinyGo", Family: "go", Language: "Go", ColorHex: "#0D9488", DetectBin: "tinygo", EnvOverride: "TINYGO_BIN", VersionArgs: []string{"version"}, SourceKey: "go_dir", BuildMode: "tinygo", WasmSupported: true},
		{ID: "gccgo", DisplayName: "GCCGo", Family: "go", Language: "Go", ColorHex: "#64748B", DetectBin: "gccgo", EnvOverride: "GCCGO_BIN", VersionArgs: []string{"--version"}, SourceKey: "go_dir", BuildMode: "gccgo", WasmSupported: false},
		{ID: "clang", DisplayName: "Clang (C)", Family: "systems", Language: "C", ColorHex: "#475569", DetectBin: "clang", EnvOverride: "CLANG_BIN", VersionArgs: []string{"--version"}, SourceKey: "c_sources", BuildMode: "clang", WasmSupported: false},
		{ID: "clang++", DisplayName: "Clang++ (C++20)", Family: "systems", Language: "C++", ColorHex: "#6366F1", DetectBin: "clang++", EnvOverride: "CLANGXX_BIN", VersionArgs: []string{"--version"}, SourceKey: "cpp_sources", BuildMode: "clang++", WasmSupported: false},
		{ID: "carve", DisplayName: "Carve (C++20)", Family: "systems", Language: "C++", ColorHex: "#D946EF", DetectBin: "carve++", EnvOverride: "CARVE_BIN", VersionArgs: []string{"--version"}, SourceKey: "cpp_sources", BuildMode: "carve", WasmSupported: false},
		{ID: "rustc", DisplayName: "Rust (rustc)", Family: "systems", Language: "Rust", ColorHex: "#EA580C", DetectBin: "rustc", EnvOverride: "RUSTC_BIN", VersionArgs: []string{"--version"}, SourceKey: "rust_src", BuildMode: "rustc", WasmSupported: true},
		{ID: "zig", DisplayName: "Zig", Family: "systems", Language: "Zig", ColorHex: "#CA8A04", DetectBin: "zig", EnvOverride: "ZIG_BIN", VersionArgs: []string{"version"}, SourceKey: "zig_src", BuildMode: "zig", WasmSupported: true},
		{ID: "blood", DisplayName: "Blood", Family: "systems", Language: "Blood", ColorHex: "#DC2626", DetectBin: "blood", EnvOverride: "BLOOD_BIN", VersionArgs: []string{"--version"}, SourceKey: "blood_src", BuildMode: "blood", WasmSupported: true},
		{ID: "taut", DisplayName: "Taut", Family: "verified", Language: "Taut", ColorHex: "#7C3AED", DetectBin: "taut", EnvOverride: "TAUT_BIN", VersionArgs: []string{"--version"}, SourceKey: "taut_src", BuildMode: "taut", WasmSupported: true},
	}
}

func loadCompilerDefs(root, overridePath string) []registry.CompilerDef {
	if overridePath != "" {
		if reg, err := registry.LoadCompilersFromPath(overridePath); err == nil && len(reg.Compilers) > 0 {
			return reg.Compilers
		}
	}
	if root != "" {
		if reg, err := registry.LoadCompilers(root); err == nil && len(reg.Compilers) > 0 {
			return reg.Compilers
		}
	}
	return defaultCompilerDefs()
}

// DetectCompilers returns the subset of supported compilers available on PATH or ~/.local/bin.
func DetectCompilers(llgoBin string) []string {
	ids, _ := DetectCompilersFromRegistry("", "", llgoBin)
	return ids
}

// DetectCompilersFromRegistry loads registry/compilers.json (or built-in defaults),
// probes all registered compilers, and returns available IDs and full status metadata.
func DetectCompilersFromRegistry(root, compilersFile, llgoBin string) ([]string, []CompilerStatus) {
	defs := loadCompilerDefs(root, compilersFile)
	resolved := resolveAllCompilers(defs, llgoBin)
	var ids []string
	statuses := make([]CompilerStatus, 0, len(resolved))
	for _, r := range resolved {
		statuses = append(statuses, r.toStatus())
		if r.Available {
			ids = append(ids, r.Def.ID)
		}
	}
	return ids, statuses
}

func resolveAllCompilers(defs []registry.CompilerDef, llgoBin string) []resolvedCompiler {
	versionCache := make(map[string]string)
	out := make([]resolvedCompiler, 0, len(defs))
	for _, def := range defs {
		bin := resolveCompilerBin(def, llgoBin)
		rc := resolvedCompiler{
			Def:       def,
			Available: bin != "",
			BinPath:   bin,
		}
		if bin != "" {
			cacheKey := bin + "|" + strings.Join(def.VersionArgs, " ")
			if v, ok := versionCache[cacheKey]; ok {
				rc.Version = v
			} else {
				v := probeCompilerVersion(bin, def.VersionArgs)
				versionCache[cacheKey] = v
				rc.Version = v
			}
		} else {
			rc.Version = "UNAVAILABLE"
		}
		out = append(out, rc)
	}
	return out
}

func (r resolvedCompiler) toStatus() CompilerStatus {
	return CompilerStatus{
		ID:            r.Def.ID,
		DisplayName:   r.Def.DisplayName,
		Family:        r.Def.Family,
		Language:      r.Def.Language,
		ColorHex:      r.Def.ColorHex,
		Available:     r.Available,
		Version:       r.Version,
		WasmSupported: r.Def.WasmSupported,
		InstallRecipe: r.Def.InstallRecipe,
	}
}

func resolveCompilerBin(def registry.CompilerDef, llgoBin string) string {
	if def.BuildMode == "llgo" || def.BuildMode == "llgo-o3" {
		if p := resolveLLGo(llgoBin); p != "" {
			return p
		}
	}
	if def.EnvOverride != "" {
		if env := strings.TrimSpace(os.Getenv(def.EnvOverride)); env != "" {
			if p := resolveExplicitBin(env); p != "" {
				return p
			}
		}
	}
	if def.DetectBin == "" {
		return ""
	}
	if p, err := exec.LookPath(def.DetectBin); err == nil {
		return p
	}
	for _, dir := range extraBinDirs() {
		cand := filepath.Join(dir, def.DetectBin)
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand
		}
	}
	return ""
}

func resolveExplicitBin(spec string) string {
	if info, err := os.Stat(spec); err == nil && !info.IsDir() {
		return spec
	}
	if p, err := exec.LookPath(spec); err == nil {
		return p
	}
	return ""
}

func resolveLLGo(llgoBin string) string {
	if llgoBin != "" {
		return resolveExplicitBin(llgoBin)
	}
	if env := strings.TrimSpace(os.Getenv("LLGO_BIN")); env != "" {
		if p := resolveExplicitBin(env); p != "" {
			return p
		}
	}
	if p, err := exec.LookPath("llgo"); err == nil {
		return p
	}
	for _, dir := range extraBinDirs() {
		cand := filepath.Join(dir, "llgo")
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand
		}
	}
	return ""
}

func extraBinDirs() []string {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, "go", "bin"),
			filepath.Join(home, ".cargo", "bin"),
		)
	}
	if runtime.GOOS == "darwin" {
		dirs = append(dirs,
			"/opt/homebrew/opt/llvm@23/bin",
			"/opt/homebrew/bin",
		)
	}
	return dirs
}

func probeCompilerVersion(bin string, args []string) string {
	if len(args) == 0 {
		args = []string{"--version"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	out, err := cmd.CombinedOutput()
	line := firstNonEmptyLine(string(out))
	if line == "" && err != nil {
		return "installed (version unavailable)"
	}
	return sanitizeHomePaths(line)
}

func firstNonEmptyLine(s string) string {
	for _, raw := range strings.Split(s, "\n") {
		t := strings.TrimSpace(raw)
		if t != "" {
			if len(t) > 120 {
				return t[:117] + "..."
			}
			return t
		}
	}
	return ""
}

// detectHostCPU returns a concise host CPU brand string for report metadata.
func detectHostCPU() string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "darwin":
		if out, err := exec.CommandContext(ctx, "sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			if s := strings.TrimSpace(string(out)); s != "" {
				return s
			}
		}
	case "linux":
		if raw, err := os.ReadFile("/proc/cpuinfo"); err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(line, "model name") {
					if _, v, ok := strings.Cut(line, ":"); ok {
						if s := strings.TrimSpace(v); s != "" {
							return s
						}
					}
				}
			}
		}
	}
	return fmt.Sprintf("%s/%s (%d cores)", runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
}

// sanitizeHomePaths replaces the current user's home directory path with "~"
// so generated reports never leak local filesystem home paths.
func sanitizeHomePaths(s string) string {
	if s == "" {
		return s
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return s
	}
	return strings.ReplaceAll(s, home, "~")
}

func specSkipsCompiler(spec Spec, compID string) bool {
	for _, s := range spec.SkipCompilers {
		if strings.EqualFold(strings.TrimSpace(s), compID) {
			return true
		}
	}
	return false
}

func specSourceForCompiler(spec Spec, def registry.CompilerDef) (single string, multi []string) {
	if spec.Sources != nil {
		if src, ok := spec.Sources[def.ID]; ok && strings.TrimSpace(src) != "" {
			return src, nil
		}
	}
	switch {
	case def.SourceKey == "go_dir":
		return spec.GoDir, nil
	case def.SourceKey == "c_sources":
		return "", spec.CSources
	case def.SourceKey == "cpp_sources":
		return "", spec.CPPSources
	case def.SourceKey == "rust_src":
		return spec.RustSrc, nil
	case def.SourceKey == "zig_src":
		return spec.ZigSrc, nil
	case def.SourceKey == "blood_src":
		return spec.BloodSrc, nil
	case def.SourceKey == "taut_src":
		return spec.TautSrc, nil
	case strings.HasPrefix(def.SourceKey, "sources:"):
		key := strings.TrimPrefix(def.SourceKey, "sources:")
		if spec.Sources != nil {
			return spec.Sources[key], nil
		}
	}
	return "", nil
}

func specSupportsCompilerDef(spec Spec, def registry.CompilerDef) bool {
	single, multi := specSourceForCompiler(spec, def)
	return strings.TrimSpace(single) != "" || len(multi) > 0
}

func buildResolvedTarget(spec Spec, rc resolvedCompiler, outPath string) (float64, error) {
	if !rc.Available || rc.BinPath == "" {
		return 0, fmt.Errorf("compiler %s not installed", rc.Def.ID)
	}
	extraFlags := spec.CompilerFlags[rc.Def.ID]
	start := time.Now()

	cmd, cleanup, err := prepareBuildCommand(spec, rc, extraFlags, outPath)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return 0, err
	}

	out, runErr := cmd.CombinedOutput()
	elapsedMS := float64(time.Since(start).Nanoseconds()) / 1e6
	if runErr != nil {
		msg := sanitizeHomePaths(strings.TrimSpace(string(out)))
		if len(msg) > 400 {
			msg = msg[:400] + "..."
		}
		return elapsedMS, fmt.Errorf("%s build failed: %v (%s)", rc.Def.ID, runErr, msg)
	}
	return elapsedMS, nil
}

func prepareBuildCommand(spec Spec, rc resolvedCompiler, extraFlags []string, outPath string) (*exec.Cmd, func(), error) {
	def := rc.Def
	singleSrc, multiSrc := specSourceForCompiler(spec, def)
	var cmd *exec.Cmd
	var cleanup func()

	switch def.BuildMode {
	case "go":
		args := []string{"build", "-trimpath"}
		args = append(args, extraFlags...)
		args = append(args, "-o", outPath, ".")
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = filepath.Join(spec.Dir, singleSrc)
		if spec.Wasm {
			cmd.Env = withEnv(os.Environ(), map[string]string{"GOOS": "wasip1", "GOARCH": "wasm"})
		}

	case "llgo", "llgo-o3":
		optFlag := "-O2"
		if def.BuildMode == "llgo-o3" {
			optFlag = "-O3"
		}
		args := []string{"build", optFlag}
		if spec.Wasm {
			args = append(args, "-wasm-profile=wasi")
		}
		args = append(args, extraFlags...)
		args = append(args, "-o", outPath, ".")
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = filepath.Join(spec.Dir, singleSrc)
		if spec.Wasm {
			cmd.Env = withEnv(os.Environ(), map[string]string{"GOOS": "wasip1", "GOARCH": "wasm"})
		}

	case "marmot":
		args := []string{"build", "-release"}
		if spec.Wasm {
			args = append(args, "-target", "wasip1/wasm")
		}
		args = append(args, extraFlags...)
		args = append(args, "-o", outPath, ".")
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = filepath.Join(spec.Dir, singleSrc)
		cmd.Env = withEnv(os.Environ(), map[string]string{"MARMOT_OUTPUT": "plain"})

	case "tinygo":
		args := []string{"build", "-opt=2"}
		if spec.Wasm {
			args = append(args, "-target=wasip1")
		}
		args = append(args, extraFlags...)
		args = append(args, "-o", outPath, ".")
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = filepath.Join(spec.Dir, singleSrc)

	case "gccgo":
		if spec.Wasm {
			return nil, nil, fmt.Errorf("gccgo does not support wasm target")
		}
		goDir := filepath.Join(spec.Dir, singleSrc)
		goFiles, err := filepath.Glob(filepath.Join(goDir, "*.go"))
		if err != nil || len(goFiles) == 0 {
			return nil, nil, fmt.Errorf("no .go files found in %s", goDir)
		}
		var srcs []string
		for _, f := range goFiles {
			if !strings.HasSuffix(f, "_test.go") {
				srcs = append(srcs, f)
			}
		}
		args := append([]string{"-O3"}, extraFlags...)
		args = append(args, srcs...)
		args = append(args, "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = goDir

	case "clang":
		args := []string{"-O3", "-fno-fast-math", "-I" + spec.Dir}
		args = append(args, spec.CFlags...)
		args = append(args, extraFlags...)
		for _, src := range multiSrc {
			args = append(args, filepath.Join(spec.Dir, src))
		}
		args = append(args, "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)

	case "clang++":
		args := []string{"-O3", "-std=c++20", "-fno-fast-math", "-I" + spec.Dir}
		args = append(args, spec.CPPFlags...)
		args = append(args, extraFlags...)
		for _, src := range multiSrc {
			args = append(args, filepath.Join(spec.Dir, src))
		}
		args = append(args, "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)

	case "carve":
		args := []string{"-O3", "-std=c++20", "-stdlib=libc++", "-fno-fast-math", "-I" + spec.Dir}
		args = append(args, spec.CPPFlags...)
		args = append(args, extraFlags...)
		for _, src := range multiSrc {
			args = append(args, filepath.Join(spec.Dir, src))
		}
		args = append(args, "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)

	case "rustc":
		args := []string{"-C", "opt-level=3"}
		if spec.Wasm {
			args = append(args, "--target", "wasm32-wasip1")
		}
		args = append(args, extraFlags...)
		args = append(args, filepath.Join(spec.Dir, singleSrc), "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)

	case "zig":
		args := []string{"build-exe", "-OReleaseFast"}
		if spec.Wasm {
			args = append(args, "-target", "wasm32-wasi")
		}
		args = append(args, extraFlags...)
		args = append(args, "-femit-bin="+outPath, filepath.Join(spec.Dir, singleSrc))
		cmd = exec.Command(rc.BinPath, args...)

	case "blood":
		pkgDir, bloodCleanup, err := prepareBloodPackageDir(filepath.Join(spec.Dir, singleSrc))
		if err != nil {
			return nil, nil, err
		}
		cleanup = bloodCleanup
		args := []string{"build", "--release"}
		if spec.Wasm {
			args = append(args, "--target", "wasm32-wasi")
		}
		args = append(args, extraFlags...)
		args = append(args, "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = pkgDir
		if runtime.GOOS == "darwin" && !spec.Wasm {
			// Ensure Apple clang / ld finds -lSystem cleanly when Homebrew LLVM is on PATH.
			curPath := os.Getenv("PATH")
			cmd.Env = withEnv(os.Environ(), map[string]string{
				"PATH": "/usr/bin:/bin:/usr/sbin:/sbin:" + curPath,
			})
		}

	case "gantry":
		srcDir := filepath.Join(spec.Dir, singleSrc)
		if absSrc, absErr := filepath.Abs(srcDir); absErr == nil {
			srcDir = absSrc
		}
		absOut := outPath
		if ao, absErr := filepath.Abs(outPath); absErr == nil {
			absOut = ao
		}
		args := []string{"build", srcDir, "--opt", "O3"}
		args = append(args, extraFlags...)
		args = append(args, "-o", absOut)
		cmd = exec.Command(rc.BinPath, args...)
		cmd.Dir = filepath.Dir(rc.BinPath)

	case "ichor":
		srcFull := filepath.Join(spec.Dir, singleSrc)
		if absSrc, absErr := filepath.Abs(srcFull); absErr == nil {
			srcFull = absSrc
		}
		absOut := outPath
		if ao, absErr := filepath.Abs(outPath); absErr == nil {
			absOut = ao
		}
		args := []string{"build"}
		if spec.Wasm {
			args = append(args, "--target", "wasm32")
		}
		args = append(args, extraFlags...)
		args = append(args, srcFull, "-o", absOut)
		cmd = exec.Command(rc.BinPath, args...)
		if rootDir := os.Getenv("ICHOR_ROOT"); rootDir != "" {
			cmd.Dir = rootDir
		} else {
			cmd.Dir = filepath.Dir(rc.BinPath)
		}

	case "taut":
		args := []string{"build", filepath.Join(spec.Dir, singleSrc), "--opt", "O3"}
		if spec.Wasm {
			args = append(args, "--target", "wasm32-wasi")
		}
		args = append(args, extraFlags...)
		args = append(args, "-o", outPath)
		cmd = exec.Command(rc.BinPath, args...)

	case "template":
		tmpl := def.NativeCmd
		if spec.Wasm {
			tmpl = def.WasmCmd
		}
		if len(tmpl) == 0 {
			return nil, nil, fmt.Errorf("compiler %s has no command template for wasm=%v", def.ID, spec.Wasm)
		}
		srcFull := filepath.Join(spec.Dir, singleSrc)
		if absSrc, absErr := filepath.Abs(srcFull); absErr == nil {
			srcFull = absSrc
		}
		absOut := outPath
		if ao, absErr := filepath.Abs(outPath); absErr == nil {
			absOut = ao
		}
		expanded := expandTemplateCmd(tmpl, rc.BinPath, srcFull, spec.Dir, absOut, extraFlags)
		if len(expanded) == 0 {
			return nil, nil, fmt.Errorf("compiler %s expanded command is empty", def.ID)
		}
		cmd = exec.Command(expanded[0], expanded[1:]...)
		cmd.Dir = spec.Dir

	default:
		return nil, nil, fmt.Errorf("unsupported build_mode %q for compiler %q", def.BuildMode, def.ID)
	}

	if len(def.Env) > 0 {
		baseEnv := cmd.Env
		if len(baseEnv) == 0 {
			baseEnv = os.Environ()
		}
		cmd.Env = withEnv(baseEnv, def.Env)
	}
	if spec.Wasm && len(def.WasmEnv) > 0 {
		baseEnv := cmd.Env
		if len(baseEnv) == 0 {
			baseEnv = os.Environ()
		}
		cmd.Env = withEnv(baseEnv, def.WasmEnv)
	}
	return cmd, cleanup, nil
}

// expandTemplateCmd substitutes {bin}, {src}, {dir}, {out}, and splices {flags}.
func expandTemplateCmd(tmpl []string, bin, src, dir, out string, flags []string) []string {
	var args []string
	for _, tok := range tmpl {
		if tok == "{flags}" {
			args = append(args, flags...)
			continue
		}
		r := strings.NewReplacer(
			"{bin}", bin,
			"{src}", src,
			"{dir}", dir,
			"{out}", out,
		)
		val := r.Replace(tok)
		if val != "" {
			args = append(args, val)
		}
	}
	return args
}

var bloodNamespaceRegex = regexp.MustCompile(`(?m)^\s*namespace\s+([A-Za-z_][A-Za-z0-9_]*)`)

func prepareBloodPackageDir(srcPath string) (string, func(), error) {
	info, err := os.Stat(srcPath)
	if err != nil {
		return "", nil, fmt.Errorf("blood source %s: %w", srcPath, err)
	}
	if info.IsDir() {
		if _, err := os.Stat(filepath.Join(srcPath, "package.blood")); err == nil {
			return srcPath, nil, nil
		}
		return "", nil, fmt.Errorf("blood directory %s missing package.blood", srcPath)
	}
	parent := filepath.Dir(srcPath)
	if _, err := os.Stat(filepath.Join(parent, "package.blood")); err == nil {
		return parent, nil, nil
	}

	// Single standalone .blood file: wrap in a temporary Blood package directory.
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return "", nil, fmt.Errorf("read blood file %s: %w", srcPath, err)
	}
	ns := "bench"
	if m := bloodNamespaceRegex.FindSubmatch(raw); len(m) == 2 {
		ns = string(m[1])
	} else {
		raw = append([]byte("namespace bench\n\n"), raw...)
	}
	tmpDir, err := os.MkdirTemp("", "llgo-blood-pkg-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temp blood pkg dir: %w", err)
	}
	pkgManifest := fmt.Sprintf("Package {\n    name: %q\n    version: \"0.1.0\"\n    entry: %q\n}\n", ns, ns+".main")
	if err := os.WriteFile(filepath.Join(tmpDir, "package.blood"), []byte(pkgManifest), 0o644); err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "main.blood"), raw, 0o644); err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, err
	}
	return tmpDir, func() { os.RemoveAll(tmpDir) }, nil
}

func withEnv(base []string, overrides map[string]string) []string {
	out := make([]string, 0, len(base)+len(overrides))
	for _, kv := range base {
		k, _, ok := strings.Cut(kv, "=")
		if ok {
			if _, replaced := overrides[k]; replaced {
				continue
			}
		}
		out = append(out, kv)
	}
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	return out
}

// measureWasmSizes returns raw and gzip-9 compressed byte sizes for a .wasm artifact.
func measureWasmSizes(wasmPath string) (rawBytes int64, gzipBytes int64, err error) {
	f, err := os.Open(wasmPath)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return 0, 0, err
	}
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return info.Size(), 0, err
	}
	if _, err := io.Copy(gz, f); err != nil {
		_ = gz.Close()
		return info.Size(), 0, err
	}
	if err := gz.Close(); err != nil {
		return info.Size(), 0, err
	}
	return info.Size(), int64(buf.Len()), nil
}

// detectWasmRuntime finds wasmtime (preferred) or node on PATH.
func detectWasmRuntime() (kind string, binPath string) {
	if p, err := exec.LookPath("wasmtime"); err == nil {
		return "wasmtime", p
	}
	if p, err := exec.LookPath("node"); err == nil {
		return "node", p
	}
	return "", ""
}

const nodeWASIRunnerJS = `import { readFileSync } from "node:fs";
import { WASI } from "node:wasi";
const args = process.argv.slice(2);
const wasi = new WASI({ version: "preview1", args, env: process.env });
const mod = await WebAssembly.compile(readFileSync(args[0]));
const inst = await WebAssembly.instantiate(mod, wasi.getImportObject());
wasi.start(inst);`
