package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	fnvOffset = uint64(0xcbf29ce484222325)
	fnvPrime  = uint64(0x100000001b3)
)

func computeFNV(n uint64) uint64 {
	h := fnvOffset
	for i := uint64(0); i < n; i++ {
		x := i*0x9e3779b97f4a7c15 + 0xbf58476d1ce4e5b9
		h = (h ^ (x & 0xff)) * fnvPrime
		h = (h ^ ((x >> 8) & 0xff)) * fnvPrime
		h = (h ^ ((x >> 16) & 0xff)) * fnvPrime
		h = (h ^ ((x >> 24) & 0xff)) * fnvPrime
	}
	return h
}

func main() {
	n := uint64(10000)
	if os.Getenv("BENCH_QUICK") == "1" {
		n = 1000
	}
	if len(os.Args) > 1 {
		if v, err := strconv.ParseUint(os.Args[1], 10, 64); err == nil && v > 0 {
			n = v
		}
	}

	start := time.Now()
	chk := computeFNV(n)
	elapsed := time.Since(start)

	fmt.Printf("RESULT cold_start checksum=%016x ops=%d elapsed_ns=%d\n", chk, n, elapsed.Nanoseconds())
	fmt.Printf("CHECKSUM %016x\n", chk)
}
