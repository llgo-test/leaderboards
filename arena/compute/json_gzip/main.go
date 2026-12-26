package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"time"
)

type record struct {
	ID     int      `json:"id"`
	Title  string   `json:"title"`
	Tags   []string `json:"tags"`
	Score  float64  `json:"score"`
	Active bool     `json:"active"`
}

func buildDataset(n int) []record {
	tagPool := []string{"go", "llvm", "compiler", "simd", "gc", "network", "crypto", "runtime", "ffi", "benchmark"}
	out := make([]record, n)
	for i := 0; i < n; i++ {
		out[i] = record{
			ID:     i + 1,
			Title:  fmt.Sprintf("item-%05d-payload", i),
			Tags:   []string{tagPool[i%len(tagPool)], tagPool[(i*3+1)%len(tagPool)], tagPool[(i*7+2)%len(tagPool)]},
			Score:  float64((i*17)%1000) * 0.25,
			Active: i%2 == 0,
		}
	}
	return out
}

func main() {
	numRecords := 600
	iters := 16
	if os.Getenv("BENCH_QUICK") == "1" {
		numRecords = 200
		iters = 4
	}
	src := buildDataset(numRecords)

	var compressed bytes.Buffer
	h := fnv.New64a()

	start := time.Now()
	var totalBytes int64
	for iter := 0; iter < iters; iter++ {
		raw, err := json.Marshal(src)
		if err != nil {
			panic(err)
		}
		compressed.Reset()
		gw := gzip.NewWriter(&compressed)
		if _, err := gw.Write(raw); err != nil {
			panic(err)
		}
		if err := gw.Close(); err != nil {
			panic(err)
		}
		totalBytes += int64(compressed.Len())

		gr, err := gzip.NewReader(bytes.NewReader(compressed.Bytes()))
		if err != nil {
			panic(err)
		}
		unpacked, err := io.ReadAll(gr)
		_ = gr.Close()
		if err != nil {
			panic(err)
		}
		var decoded []record
		if err := json.Unmarshal(unpacked, &decoded); err != nil {
			panic(err)
		}
		if len(decoded) != len(src) {
			panic("decoded length mismatch")
		}
		_, _ = h.Write(unpacked)
	}
	elapsed := time.Since(start)

	chk := fmt.Sprintf("%016x", h.Sum64())
	fmt.Printf("RESULT json_gzip checksum=%s ops=%d elapsed_ns=%d compressed_bytes=%d\n",
		chk, iters, elapsed.Nanoseconds(), totalBytes)
	fmt.Printf("CHECKSUM %s\n", chk)
}
