package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultN  = 200000
	quickN    = 40000
	fnvOffset = uint64(0xcbf29ce484222325)
	fnvPrime  = uint64(0x100000001b3)
)

func fnvU32LE(h uint64, v uint32) uint64 {
	h = (h ^ uint64(v&0xff)) * fnvPrime
	h = (h ^ uint64((v>>8)&0xff)) * fnvPrime
	h = (h ^ uint64((v>>16)&0xff)) * fnvPrime
	h = (h ^ uint64((v>>24)&0xff)) * fnvPrime
	return h
}

func fnvU64LE(h uint64, v uint64) uint64 {
	h = fnvU32LE(h, uint32(v))
	h = fnvU32LE(h, uint32(v>>32))
	return h
}

func mix64(z uint64) uint64 {
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

type record struct {
	id      uint64
	tenant  uint64
	score   uint64
	flags   uint64
	payload uint64
}

func runKernel(n int) (checksum uint64, primeCount uint64, matched uint64) {
	// Stage 1: Sieve of Eratosthenes up to n.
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
	primeHash := fnvOffset
	for i := 2; i <= n; i++ {
		if isComp[i] == 0 {
			primeCount++
			primeHash = fnvU32LE(primeHash, uint32(i))
		}
	}

	// Stage 2: Deterministic structured record generation, filtering & aggregation.
	state := uint64(0x243f6a8885a308d3)
	var buckets [64]uint64
	recHash := fnvOffset
	for i := 0; i < n; i++ {
		state += 0x9e3779b97f4a7c15
		r := mix64(state)
		rec := record{
			id:      uint64(i),
			tenant:  r & 63,
			score:   (r >> 8) & 1023,
			flags:   (r >> 20) & 15,
			payload: r ^ (uint64(i) * 0x9e3779b97f4a7c15),
		}
		if (rec.flags&3) != 0 && rec.score >= 256 && (rec.tenant%5) != 0 {
			matched++
			buckets[rec.tenant] += rec.score*17 + (rec.payload & 0xffff)
			recHash = fnvU32LE(recHash, uint32(rec.payload))
		}
	}

	// Stage 3: Fold bucket aggregates into final digest.
	finalH := primeHash ^ recHash ^ (primeCount * 0x9e3779b97f4a7c15) ^ (matched * 0xbf58476d1ce4e5b9)
	for b := 0; b < 64; b++ {
		finalH = fnvU64LE(finalH, buckets[b])
	}
	return finalH, primeCount, matched
}

func main() {
	n := defaultN
	if os.Getenv("BENCH_QUICK") == "1" {
		n = quickN
	}
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v >= 2 {
			n = v
		}
	}

	start := time.Now()
	chk, primes, matched := runKernel(n)
	elapsed := time.Since(start)

	fmt.Printf("RESULT wasm_kernel checksum=%016x ops=%d elapsed_ns=%d primes=%d matched=%d\n",
		chk, n, elapsed.Nanoseconds(), primes, matched)
	fmt.Printf("CHECKSUM %016x\n", chk)
}
