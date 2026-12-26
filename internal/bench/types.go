package bench

// Spec defines a benchmark manifest loaded from arena/<dim>/<id>/bench.json.
type Spec struct {
	ID          string   `json:"id"`
	Dimension   string   `json:"dimension"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	GoDir       string   `json:"go_dir,omitempty"`
	CSources    []string `json:"c_sources,omitempty"`
	CFlags      []string `json:"c_flags,omitempty"`
	CPPSources  []string `json:"cpp_sources,omitempty"`
	CPPFlags    []string `json:"cpp_flags,omitempty"`
	RustSrc     string   `json:"rust_src,omitempty"`
	ZigSrc      string   `json:"zig_src,omitempty"`
	Args        []string `json:"args,omitempty"`
	QuickArgs   []string `json:"quick_args,omitempty"`
	Dir         string   `json:"-"`
}

// Config configures a benchrun execution.
type Config struct {
	Root      string
	Arena     string // comma-separated IDs/dimensions or "all"
	Compilers []string
	LLGoBin   string
	Runs      int
	Warmup    int
	Quick     bool
	KeepBins  string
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
	Compiler      string      `json:"compiler"`
	Status        string      `json:"status"` // PASS, MISMATCH, BUILD_FAIL, RUN_FAIL, SKIP
	Error         string      `json:"error,omitempty"`
	BinaryPath    string      `json:"binary_path,omitempty"`
	Checksum      string      `json:"checksum,omitempty"`
	BuildMS       float64     `json:"build_ms"`
	StrippedBytes int64       `json:"stripped_bytes"`
	MedianMS      float64     `json:"median_ms"`
	IQRMS         float64     `json:"iqr_ms"`
	MinMS         float64     `json:"min_ms"`
	MaxMS         float64     `json:"max_ms"`
	MaxRSSKB      int64       `json:"max_rss_kb"`
	UserMS        float64     `json:"user_ms"`
	SysMS         float64     `json:"sys_ms"`
	SpeedupVsGo   float64     `json:"speedup_vs_go,omitempty"`
	SubResults    []SubResult `json:"sub_results,omitempty"`
}

// BenchmarkReport aggregates all compiler runs for a single benchmark.
type BenchmarkReport struct {
	ID          string        `json:"id"`
	Dimension   string        `json:"dimension"`
	Title       string        `json:"title"`
	RefChecksum string        `json:"ref_checksum"`
	RefCompiler string        `json:"ref_compiler"`
	Compilers   []CompilerRun `json:"compilers"`
}

// SuiteReport is the top-level JSON report emitted by benchrun.
type SuiteReport struct {
	Timestamp  string            `json:"timestamp"`
	GOOS       string            `json:"goos"`
	GOARCH     string            `json:"goarch"`
	Quick      bool              `json:"quick"`
	Runs       int               `json:"runs"`
	Warmup     int               `json:"warmup"`
	Compilers  []string          `json:"compilers"`
	Benchmarks []BenchmarkReport `json:"benchmarks"`
}
