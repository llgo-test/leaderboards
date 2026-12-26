package bench

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DiscoverSpecs scans arena/ under root for bench.json files.
func DiscoverSpecs(root, filter string) ([]Spec, error) {
	arenaDir := filepath.Join(root, "arena")
	var specs []Spec
	err := filepath.WalkDir(arenaDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || d.Name() != "bench.json" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		var s Spec
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		s.Dir = filepath.Dir(path)
		specs = append(specs, s)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("discover arena specs: %w", err)
	}

	sort.Slice(specs, func(i, j int) bool {
		if specs[i].Dimension != specs[j].Dimension {
			return specs[i].Dimension < specs[j].Dimension
		}
		return specs[i].ID < specs[j].ID
	})

	if filter == "" || filter == "all" {
		return specs, nil
	}
	want := make(map[string]bool)
	for _, tok := range strings.Split(filter, ",") {
		t := strings.TrimSpace(tok)
		if t != "" {
			want[t] = true
		}
	}
	var filtered []Spec
	for _, s := range specs {
		if want[s.ID] || want[s.Dimension] {
			filtered = append(filtered, s)
		}
	}
	return filtered, nil
}

// DetectCompilers returns the subset of supported compilers available on PATH.
func DetectCompilers(llgoBin string) []string {
	var found []string
	if _, err := exec.LookPath("go"); err == nil {
		found = append(found, "go")
	}
	if resolveLLGo(llgoBin) != "" {
		found = append(found, "llgo")
	}
	for _, c := range []string{"clang", "clang++", "rustc", "zig"} {
		if _, err := exec.LookPath(c); err == nil {
			found = append(found, c)
		}
	}
	return found
}

func resolveLLGo(llgoBin string) string {
	if llgoBin != "" {
		if info, err := os.Stat(llgoBin); err == nil && !info.IsDir() {
			return llgoBin
		}
		if p, err := exec.LookPath(llgoBin); err == nil {
			return p
		}
		return ""
	}
	if env := os.Getenv("LLGO_BIN"); env != "" {
		if info, err := os.Stat(env); err == nil && !info.IsDir() {
			return env
		}
	}
	if p, err := exec.LookPath("llgo"); err == nil {
		return p
	}
	return ""
}

// RunSuite executes all selected benchmarks across the configured compilers.
func RunSuite(cfg Config) (*SuiteReport, error) {
	if cfg.Runs <= 0 {
		cfg.Runs = 5
	}
	if cfg.Warmup < 0 {
		cfg.Warmup = 1
	}
	specs, err := DiscoverSpecs(cfg.Root, cfg.Arena)
	if err != nil {
		return nil, err
	}
	if len(specs) == 0 {
		return nil, fmt.Errorf("no benchmarks matched filter %q under %s/arena", cfg.Arena, cfg.Root)
	}

	compilers := cfg.Compilers
	if len(compilers) == 0 {
		compilers = DetectCompilers(cfg.LLGoBin)
	}
	if len(compilers) == 0 {
		return nil, fmt.Errorf("no supported compilers found")
	}

	binDir := cfg.KeepBins
	var cleanupDir string
	if binDir == "" {
		tmp, err := os.MkdirTemp("", "llgo-benchrun-*")
		if err != nil {
			return nil, fmt.Errorf("create temp bin dir: %w", err)
		}
		binDir = tmp
		cleanupDir = tmp
	} else {
		absDir, err := filepath.Abs(binDir)
		if err != nil {
			return nil, fmt.Errorf("resolve keep-bins path %s: %w", binDir, err)
		}
		binDir = absDir
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir %s: %w", binDir, err)
		}
	}
	if cleanupDir != "" {
		defer os.RemoveAll(cleanupDir)
	}

	report := &SuiteReport{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		GOOS:      runtime.GOOS,
		GOARCH:    runtime.GOARCH,
		Quick:     cfg.Quick,
		Runs:      cfg.Runs,
		Warmup:    cfg.Warmup,
		Compilers: compilers,
	}

	for _, spec := range specs {
		br := runOneBenchmark(spec, compilers, cfg, binDir)
		report.Benchmarks = append(report.Benchmarks, br)
	}
	return report, nil
}

type compiledTarget struct {
	index   int
	binPath string
	run     *CompilerRun
}

func runOneBenchmark(spec Spec, compilers []string, cfg Config, binDir string) BenchmarkReport {
	br := BenchmarkReport{
		ID:        spec.ID,
		Dimension: spec.Dimension,
		Title:     spec.Title,
		Compilers: make([]CompilerRun, len(compilers)),
	}

	var active []compiledTarget
	for i, comp := range compilers {
		br.Compilers[i] = CompilerRun{Compiler: comp}
		if !specSupportsCompiler(spec, comp) {
			br.Compilers[i].Status = "SKIP"
			continue
		}
		binPath := filepath.Join(binDir, fmt.Sprintf("%s__%s", spec.ID, comp))
		buildMS, err := buildTarget(spec, comp, cfg.LLGoBin, binPath)
		br.Compilers[i].BuildMS = buildMS
		if err != nil {
			br.Compilers[i].Status = "BUILD_FAIL"
			br.Compilers[i].Error = err.Error()
			continue
		}
		br.Compilers[i].BinaryPath = binPath
		br.Compilers[i].StrippedBytes = measureStrippedSize(binPath)
		active = append(active, compiledTarget{index: i, binPath: binPath, run: &br.Compilers[i]})
	}

	if len(active) == 0 {
		return br
	}

	// Warmup and deterministic checksum verification pass.
	refSubChecksums := make(map[string]string)
	var verified []compiledTarget
	warmupCount := cfg.Warmup
	if warmupCount < 1 {
		warmupCount = 1
	}

	for _, t := range active {
		var lastOut parsedOutput
		var runErr error
		for w := 0; w < warmupCount; w++ {
			out, _, err := executeBinary(t.binPath, spec, cfg.Quick)
			if err != nil {
				runErr = err
				break
			}
			lastOut = out
		}
		if runErr != nil {
			t.run.Status = "RUN_FAIL"
			t.run.Error = runErr.Error()
			continue
		}
		if lastOut.checksum == "" {
			t.run.Status = "RUN_FAIL"
			t.run.Error = "missing CHECKSUM line in benchmark stdout"
			continue
		}
		t.run.Checksum = lastOut.checksum
		if br.RefChecksum == "" {
			br.RefChecksum = lastOut.checksum
			br.RefCompiler = t.run.Compiler
			for _, sr := range lastOut.subs {
				if sr.Checksum != "" {
					refSubChecksums[sr.Name] = sr.Checksum
				}
			}
		} else {
			if lastOut.checksum != br.RefChecksum {
				t.run.Status = "MISMATCH"
				t.run.Error = fmt.Sprintf("checksum %s != ref(%s) %s", lastOut.checksum, br.RefCompiler, br.RefChecksum)
				continue
			}
			mismatch := ""
			for _, sr := range lastOut.subs {
				if sr.Checksum == "" {
					continue
				}
				if ref, ok := refSubChecksums[sr.Name]; ok && ref != sr.Checksum {
					mismatch = fmt.Sprintf("subcase %s checksum %s != ref %s", sr.Name, sr.Checksum, ref)
					break
				}
				if _, ok := refSubChecksums[sr.Name]; !ok {
					refSubChecksums[sr.Name] = sr.Checksum
				}
			}
			if mismatch != "" {
				t.run.Status = "MISMATCH"
				t.run.Error = mismatch
				continue
			}
		}
		verified = append(verified, t)
	}

	if len(verified) == 0 {
		return br
	}

	// Interleaved alternating measured iterations.
	type sampleAccum struct {
		wallMS   []float64
		userMS   []float64
		sysMS    []float64
		maxRSSKB int64
		subNS    map[string][]int64
		subMeta  map[string]SubResult
		subOrder []string
	}
	accums := make(map[int]*sampleAccum, len(verified))
	for _, t := range verified {
		accums[t.index] = &sampleAccum{
			subNS:   make(map[string][]int64),
			subMeta: make(map[string]SubResult),
		}
	}

	for round := 0; round < cfg.Runs; round++ {
		order := make([]compiledTarget, len(verified))
		copy(order, verified)
		if round%2 == 1 {
			for l, r := 0, len(order)-1; l < r; l, r = l+1, r-1 {
				order[l], order[r] = order[r], order[l]
			}
		}
		for _, t := range order {
			if t.run.Status == "RUN_FAIL" || t.run.Status == "MISMATCH" {
				continue
			}
			out, proc, err := executeBinary(t.binPath, spec, cfg.Quick)
			if err != nil {
				t.run.Status = "RUN_FAIL"
				t.run.Error = err.Error()
				continue
			}
			if out.checksum != br.RefChecksum {
				t.run.Status = "MISMATCH"
				t.run.Error = fmt.Sprintf("round %d checksum %s != ref %s", round+1, out.checksum, br.RefChecksum)
				continue
			}
			a := accums[t.index]
			a.wallMS = append(a.wallMS, proc.wallMS)
			a.userMS = append(a.userMS, proc.userMS)
			a.sysMS = append(a.sysMS, proc.sysMS)
			if proc.maxRSSKB > a.maxRSSKB {
				a.maxRSSKB = proc.maxRSSKB
			}
			for _, sr := range out.subs {
				if _, seen := a.subMeta[sr.Name]; !seen {
					a.subOrder = append(a.subOrder, sr.Name)
				}
				a.subMeta[sr.Name] = sr
				a.subNS[sr.Name] = append(a.subNS[sr.Name], sr.ElapsedNS)
			}
		}
	}

	goMedian := 0.0
	for _, t := range verified {
		if t.run.Status != "" {
			continue
		}
		a := accums[t.index]
		if len(a.wallMS) == 0 {
			t.run.Status = "RUN_FAIL"
			continue
		}
		t.run.Status = "PASS"
		med, iqr, minV, maxV := summarizeFloats(a.wallMS)
		t.run.MedianMS = med
		t.run.IQRMS = iqr
		t.run.MinMS = minV
		t.run.MaxMS = maxV
		t.run.UserMS, _, _, _ = summarizeFloats(a.userMS)
		t.run.SysMS, _, _, _ = summarizeFloats(a.sysMS)
		t.run.MaxRSSKB = a.maxRSSKB

		for _, name := range a.subOrder {
			meta := a.subMeta[name]
			medNS := medianInt64(a.subNS[name])
			meta.ElapsedNS = medNS
			if meta.Ops > 0 {
				meta.NSPerOp = float64(medNS) / float64(meta.Ops)
			}
			t.run.SubResults = append(t.run.SubResults, meta)
		}
		if t.run.Compiler == "go" {
			goMedian = med
		}
	}

	if goMedian > 0 {
		for i := range br.Compilers {
			if br.Compilers[i].Status == "PASS" && br.Compilers[i].MedianMS > 0 {
				br.Compilers[i].SpeedupVsGo = goMedian / br.Compilers[i].MedianMS
			}
		}
	}
	return br
}

func specSupportsCompiler(spec Spec, comp string) bool {
	switch comp {
	case "go", "llgo", "llgo-o3":
		return spec.GoDir != ""
	case "clang":
		return len(spec.CSources) > 0
	case "clang++":
		return len(spec.CPPSources) > 0
	case "rustc":
		return spec.RustSrc != ""
	case "zig":
		return spec.ZigSrc != ""
	default:
		return false
	}
}

func buildTarget(spec Spec, comp, llgoBin, outPath string) (float64, error) {
	start := time.Now()
	var cmd *exec.Cmd
	switch comp {
	case "go":
		cmd = exec.Command("go", "build", "-trimpath", "-o", outPath, ".")
		cmd.Dir = filepath.Join(spec.Dir, spec.GoDir)
	case "llgo", "llgo-o3":
		bin := resolveLLGo(llgoBin)
		if bin == "" {
			return 0, fmt.Errorf("llgo binary not found (set --llgo-bin or LLGO_BIN)")
		}
		optFlag := "-O2"
		if comp == "llgo-o3" {
			optFlag = "-O3"
		}
		cmd = exec.Command(bin, "build", optFlag, "-o", outPath, ".")
		cmd.Dir = filepath.Join(spec.Dir, spec.GoDir)
	case "clang":
		args := []string{"-O3", "-fno-fast-math", "-I" + spec.Dir}
		args = append(args, spec.CFlags...)
		for _, src := range spec.CSources {
			args = append(args, filepath.Join(spec.Dir, src))
		}
		args = append(args, "-o", outPath)
		cmd = exec.Command("clang", args...)
	case "clang++":
		args := []string{"-O3", "-std=c++20", "-fno-fast-math", "-I" + spec.Dir}
		args = append(args, spec.CPPFlags...)
		for _, src := range spec.CPPSources {
			args = append(args, filepath.Join(spec.Dir, src))
		}
		args = append(args, "-o", outPath)
		cmd = exec.Command("clang++", args...)
	case "rustc":
		cmd = exec.Command("rustc", "-C", "opt-level=3", filepath.Join(spec.Dir, spec.RustSrc), "-o", outPath)
	case "zig":
		cmd = exec.Command("zig", "build-exe", "-OReleaseFast", "-femit-bin="+outPath, filepath.Join(spec.Dir, spec.ZigSrc))
	default:
		return 0, fmt.Errorf("unsupported compiler %q", comp)
	}

	out, err := cmd.CombinedOutput()
	elapsedMS := float64(time.Since(start).Nanoseconds()) / 1e6
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 400 {
			msg = msg[:400] + "..."
		}
		return elapsedMS, fmt.Errorf("%s build failed: %v (%s)", comp, err, msg)
	}
	return elapsedMS, nil
}

type procStats struct {
	wallMS   float64
	userMS   float64
	sysMS    float64
	maxRSSKB int64
}

type parsedOutput struct {
	checksum string
	subs     []SubResult
}

func executeBinary(binPath string, spec Spec, quick bool) (parsedOutput, procStats, error) {
	args := spec.Args
	if quick && len(spec.QuickArgs) > 0 {
		args = spec.QuickArgs
	}
	cmd := exec.Command(binPath, args...)
	cmd.Env = os.Environ()
	if quick {
		cmd.Env = append(cmd.Env, "BENCH_QUICK=1")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	wall := time.Since(start)
	stats := procStats{wallMS: float64(wall.Nanoseconds()) / 1e6}
	if cmd.ProcessState != nil {
		stats.userMS = float64(cmd.ProcessState.UserTime().Nanoseconds()) / 1e6
		stats.sysMS = float64(cmd.ProcessState.SystemTime().Nanoseconds()) / 1e6
		stats.maxRSSKB = extractMaxRSSKB(cmd.ProcessState)
	}
	if err != nil {
		return parsedOutput{}, stats, fmt.Errorf("exec %s: %v (stderr: %s)", filepath.Base(binPath), err, strings.TrimSpace(stderr.String()))
	}
	return ParseStdout(stdout.String()), stats, nil
}

// ParseStdout parses canonical RESULT and CHECKSUM lines from a benchmark binary.
func ParseStdout(stdout string) parsedOutput {
	var out parsedOutput
	sc := bufio.NewScanner(strings.NewReader(stdout))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "CHECKSUM":
			out.checksum = fields[1]
		case "RESULT":
			sr := SubResult{
				Name:   fields[1],
				Extras: make(map[string]string),
			}
			for _, kv := range fields[2:] {
				k, v, ok := strings.Cut(kv, "=")
				if !ok {
					continue
				}
				switch k {
				case "checksum":
					sr.Checksum = v
				case "ops":
					if n, err := strconv.ParseInt(v, 10, 64); err == nil {
						sr.Ops = n
					}
				case "elapsed_ns":
					if n, err := strconv.ParseInt(v, 10, 64); err == nil {
						sr.ElapsedNS = n
					}
				default:
					sr.Extras[k] = v
				}
			}
			if sr.Ops > 0 && sr.ElapsedNS > 0 {
				sr.NSPerOp = float64(sr.ElapsedNS) / float64(sr.Ops)
			}
			if len(sr.Extras) == 0 {
				sr.Extras = nil
			}
			out.subs = append(out.subs, sr)
		}
	}
	return out
}

func measureStrippedSize(binPath string) int64 {
	info, err := os.Stat(binPath)
	if err != nil {
		return 0
	}
	origSize := info.Size()
	stripBin, err := exec.LookPath("strip")
	if err != nil {
		return origSize
	}
	tmpCopy := binPath + ".strip-tmp"
	if err := copyFile(binPath, tmpCopy); err != nil {
		return origSize
	}
	defer os.Remove(tmpCopy)
	if err := exec.Command(stripBin, tmpCopy).Run(); err != nil {
		return origSize
	}
	if sInfo, err := os.Stat(tmpCopy); err == nil {
		return sInfo.Size()
	}
	return origSize
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// summarizeFloats returns median, IQR (Q3 - Q1), min, and max.
func summarizeFloats(vals []float64) (median, iqr, minV, maxV float64) {
	if len(vals) == 0 {
		return 0, 0, 0, 0
	}
	s := make([]float64, len(vals))
	copy(s, vals)
	sort.Float64s(s)
	n := len(s)
	minV = s[0]
	maxV = s[n-1]
	median = percentile(s, 0.50)
	q1 := percentile(s, 0.25)
	q3 := percentile(s, 0.75)
	iqr = q3 - q1
	return median, iqr, minV, maxV
}

func percentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	pos := p * float64(n-1)
	lo := int(pos)
	hi := lo + 1
	if hi >= n {
		return sorted[n-1]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

func medianInt64(vals []int64) int64 {
	if len(vals) == 0 {
		return 0
	}
	s := make([]int64, len(vals))
	copy(s, vals)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	m := len(s) / 2
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}
