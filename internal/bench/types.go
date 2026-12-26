package bench

// Spec defines a benchmark manifest loaded from arena/<dim>/<id>/bench.json.
type Spec struct {
	ID            string              `json:"id"`
	Dimension     string              `json:"dimension"`
	Title         string              `json:"title"`
	Description   string              `json:"description"`
	GoDir         string              `json:"go_dir,omitempty"`
	CSources      []string            `json:"c_sources,omitempty"`
	CFlags        []string            `json:"c_flags,omitempty"`
	CPPSources    []string            `json:"cpp_sources,omitempty"`
	CPPFlags      []string            `json:"cpp_flags,omitempty"`
	RustSrc       string              `json:"rust_src,omitempty"`
	ZigSrc        string              `json:"zig_src,omitempty"`
	BloodSrc      string              `json:"blood_src,omitempty"`
	TautSrc       string              `json:"taut_src,omitempty"`
	Sources       map[string]string   `json:"sources,omitempty"`
	CompilerFlags map[string][]string `json:"compiler_flags,omitempty"`
	Wasm          bool                `json:"wasm,omitempty"`
	SkipCompilers []string            `json:"skip_compilers,omitempty"`
	Args          []string            `json:"args,omitempty"`
	QuickArgs     []string            `json:"quick_args,omitempty"`
	Dir           string              `json:"-"`
}

// Config configures a benchrun execution.
type Config struct {
	Root             string
	Arena            string // comma-separated IDs/dimensions or "all"
	Compilers        []string
	CompilersFile    string // optional override path to registry/compilers.json
	LLGoBin          string
	Runs             int
	Warmup           int
	Quick            bool
	KeepBins         string
	MeasureWarmBuild bool
	AllowPartial     bool
}

// CompilerStatus records metadata and availability for a registered competitor toolchain.
type CompilerStatus struct {
	ID            string `json:"id"`
	DisplayName   string `json:"display_name"`
	Family        string `json:"family"`
	Language      string `json:"language"`
	ColorHex      string `json:"color_hex"`
	Available     bool   `json:"available"`
	Version       string `json:"version"`
	WasmSupported bool   `json:"wasm_supported"`
	InstallRecipe string `json:"install_recipe,omitempty"`
}

// SubResult captures a single parsed RESULT line from benchmark stdout.
type SubResult struct {
	Name      string            `json:"name"`
	Checksum  string            `json:"checksum"`
	Ops       int64             `json:"ops"`
	ElapsedNS int64             `json:"elapsed_ns"`
	NSPerOp   float64           `json:"ns_per_op"`
	Extras    map[string]string `json:"extras,omitempty"`
}

// CompilerRun summarizes build, verification, and timing metrics for one compiler on one benchmark.
type CompilerRun struct {
	Compiler        string      `json:"compiler"`
	CompilerFamily  string      `json:"compiler_family,omitempty"`
	CompilerVersion string      `json:"compiler_version,omitempty"`
	Status          string      `json:"status"` // PASS, MISMATCH, BUILD_FAIL, RUN_FAIL, SKIP, UNAVAILABLE
	Error           string      `json:"error,omitempty"`
	BinaryPath      string      `json:"binary_path,omitempty"`
	Checksum        string      `json:"checksum,omitempty"`
	BuildMS         float64     `json:"build_ms"`
	ColdBuildMS     float64     `json:"cold_build_ms,omitempty"`
	WarmBuildMS     float64     `json:"warm_build_ms,omitempty"`
	StrippedBytes   int64       `json:"stripped_bytes"`
	WasmBytes       int64       `json:"wasm_bytes,omitempty"`
	WasmGzipBytes   int64       `json:"wasm_gzip_bytes,omitempty"`
	WasmRuntime     string      `json:"wasm_runtime,omitempty"`
	MedianMS        float64     `json:"median_ms"`
	IQRMS           float64     `json:"iqr_ms"`
	MinMS           float64     `json:"min_ms"`
	MaxMS           float64     `json:"max_ms"`
	MaxRSSKB        int64       `json:"max_rss_kb"`
	UserMS          float64     `json:"user_ms"`
	SysMS           float64     `json:"sys_ms"`
	SpeedupVsGo     float64     `json:"speedup_vs_go,omitempty"`
	SubResults      []SubResult `json:"sub_results,omitempty"`
}

// BenchmarkReport aggregates all compiler runs for a single benchmark.
type BenchmarkReport struct {
	ID          string        `json:"id"`
	Dimension   string        `json:"dimension"`
	Title       string        `json:"title"`
	Wasm        bool          `json:"wasm,omitempty"`
	RefChecksum string        `json:"ref_checksum"`
	RefCompiler string        `json:"ref_compiler"`
	Compilers   []CompilerRun `json:"compilers"`
}

// SuiteReport is the top-level JSON report emitted by benchrun.
type SuiteReport struct {
	Timestamp    string            `json:"timestamp"`
	GOOS         string            `json:"goos"`
	GOARCH       string            `json:"goarch"`
	HostCPU      string            `json:"host_cpu,omitempty"`
	Quick        bool              `json:"quick"`
	Runs         int               `json:"runs"`
	Warmup       int               `json:"warmup"`
	Compilers    []string          `json:"compilers"`
	CompilerInfo []CompilerStatus  `json:"compiler_info,omitempty"`
	Benchmarks   []BenchmarkReport `json:"benchmarks"`
}
