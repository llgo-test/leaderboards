package bench

import (
	"math"
	"strings"
	"testing"
)

func TestParseStdout(t *testing.T) {
	raw := strings.Join([]string{
		"RESULT direct checksum=1234abcd ops=1000000 elapsed_ns=2500000",
		"RESULT http_plaintext checksum=deadbeef ops=5000 elapsed_ns=50000000 qps=100000 p50_us=42 p99_us=180",
		"CHECKSUM cafebabe",
	}, "\n")

	parsed := ParseStdout(raw)
	if parsed.checksum != "cafebabe" {
		t.Fatalf("checksum = %q, want cafebabe", parsed.checksum)
	}
	if len(parsed.subs) != 2 {
		t.Fatalf("len(subs) = %d, want 2", len(parsed.subs))
	}
	if parsed.subs[0].Name != "direct" || math.Abs(parsed.subs[0].NSPerOp-2.5) > 1e-9 {
		t.Fatalf("unexpected sub[0]: %+v", parsed.subs[0])
	}
	if parsed.subs[1].Extras["qps"] != "100000" || parsed.subs[1].Extras["p99_us"] != "180" {
		t.Fatalf("unexpected sub[1] extras: %+v", parsed.subs[1].Extras)
	}
}

func TestSummarizeFloats(t *testing.T) {
	vals := []float64{10, 2, 4, 8, 6}
	med, iqr, minV, maxV := summarizeFloats(vals)
	if med != 6 || iqr != 4 || minV != 2 || maxV != 10 {
		t.Fatalf("got med=%v iqr=%v min=%v max=%v, want 6, 4, 2, 10", med, iqr, minV, maxV)
	}
}

func TestRenderMarkdown(t *testing.T) {
	rep := &SuiteReport{
		GOOS:      "darwin",
		GOARCH:    "arm64",
		Runs:      3,
		Quick:     true,
		Compilers: []string{"go", "llgo"},
		Benchmarks: []BenchmarkReport{
			{
				ID:        "nbody",
				Dimension: "compute",
				Title:     "N-Body",
				Compilers: []CompilerRun{
					{
						Compiler:      "go",
						Status:        "PASS",
						MedianMS:      100,
						IQRMS:         2,
						MinMS:         99,
						MaxMS:         102,
						SpeedupVsGo:   1.0,
						BuildMS:       120,
						StrippedBytes: 1024 * 1024,
						MaxRSSKB:      4096,
						Checksum:      "abc123",
					},
					{
						Compiler:      "llgo",
						Status:        "PASS",
						MedianMS:      50,
						IQRMS:         1,
						MinMS:         49,
						MaxMS:         51,
						SpeedupVsGo:   2.0,
						BuildMS:       200,
						StrippedBytes: 512 * 1024,
						MaxRSSKB:      2048,
						Checksum:      "abc123",
					},
				},
			},
		},
	}

	md := RenderMarkdown(rep)
	if !strings.Contains(md, "2.00x") || !strings.Contains(md, "`nbody`") {
		t.Fatalf("unexpected rendered markdown:\n%s", md)
	}
}
