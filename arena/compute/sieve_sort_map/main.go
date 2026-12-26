package main

import (
	"fmt"
	"os"
	"slices"
	"time"
)

const (
	fnvOffset uint64 = 14695981039346656037
	fnvPrime  uint64 = 1099511628211
	lcgMul    uint64 = 6364136223846793005
	lcgInc    uint64 = 1442695040888963407
)

func mixKey(i uint64) uint64 {
	x := (i + 1) * 0x9e3779b97f4a7c15
	return x ^ (x >> 32)
}

//go:noinline
func runSieve(n int) uint64 {
	isComp := make([]byte, n+1)
	isComp[0] = 1
	isComp[1] = 1
	for p := 2; p*p <= n; p++ {
		if isComp[p] == 0 {
			for m := p * p; m <= n; m += p {
				isComp[m] = 1
			}
		}
	}
	var count uint64
	h := fnvOffset
	for i := 2; i <= n; i++ {
		if isComp[i] == 0 {
			count++
			h = (h ^ uint64(i)) * fnvPrime
		}
	}
	return h ^ (count << 32)
}

//go:noinline
func runSortI64(arr []int64) {
	slices.Sort(arr)
}

//go:noinline
func runHashMapLookup(numKeys, numLookups int) uint64 {
	m := make(map[uint64]uint64, numKeys)
	for i := 0; i < numKeys; i++ {
		k := mixKey(uint64(i))
		m[k] = k ^ 0x517cc1b727220a95
	}
	var rng uint64 = 0x123456789abcdef0
	acc := fnvOffset
	var hits uint64
	span := uint64(numKeys) * 2
	for i := 0; i < numLookups; i++ {
		rng = rng*lcgMul + lcgInc
		qIdx := rng % span
		qk := mixKey(qIdx)
		if val, ok := m[qk]; ok {
			acc = (acc^val)*fnvPrime + 1
			hits++
		} else {
			acc = (acc ^ qk) * fnvPrime
		}
	}
	return acc ^ (hits << 32)
}

func main() {
	sieveN := 4000000
	sortN := 500000
	mapKeys := 100000
	mapLookups := 1000000
	quick := os.Getenv("BENCH_QUICK") == "1"
	if len(os.Args) > 1 && os.Args[1] == "quick" {
		quick = true
	}
	if quick {
		sieveN = 500000
		sortN = 100000
		mapKeys = 20000
		mapLookups = 200000
	}

	// 1. Sieve of Eratosthenes
	t0 := time.Now()
	cSieve := runSieve(sieveN)
	dSieve := time.Since(t0)
	fmt.Printf("RESULT sieve checksum=%016x ops=%d elapsed_ns=%d\n", cSieve, sieveN, dSieve.Nanoseconds())

	// 2. In-place int64 sort
	arr := make([]int64, sortN)
	var rng uint64 = 0x9e3779b97f4a7c15
	for i := 0; i < sortN; i++ {
		rng = rng*lcgMul + lcgInc
		arr[i] = int64(rng ^ (rng >> 33))
	}
	t0 = time.Now()
	runSortI64(arr)
	dSort := time.Since(t0)
	cSort := fnvOffset
	for _, v := range arr {
		cSort = (cSort ^ uint64(v)) * fnvPrime
	}
	fmt.Printf("RESULT sort_i64 checksum=%016x ops=%d elapsed_ns=%d\n", cSort, sortN, dSort.Nanoseconds())

	// 3. HashMap insert + mixed hit/miss lookups
	t0 = time.Now()
	cMap := runHashMapLookup(mapKeys, mapLookups)
	dMap := time.Since(t0)
	fmt.Printf("RESULT hashmap_lookup checksum=%016x ops=%d elapsed_ns=%d\n", cMap, mapKeys+mapLookups, dMap.Nanoseconds())

	combined := cSieve ^ cSort ^ cMap
	fmt.Printf("CHECKSUM %016x\n", combined)
}
