package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	numShards   = 64
	initKeys    = 1024
	defaultOps  = 400000
	quickOps    = 40000
	defaultWork = 8
)

type shard struct {
	mu  sync.Mutex
	m   map[uint64]uint64
	pad [64]byte
}

func mix64(z uint64) uint64 {
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func nextRand(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	return mix64(*state)
}

func shardIndex(key uint64) uint64 {
	return mix64(key) & (numShards - 1)
}

func main() {
	opsPerWorker := defaultOps
	workers := defaultWork
	if os.Getenv("BENCH_QUICK") == "1" {
		opsPerWorker = quickOps
	}
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			opsPerWorker = v
		}
	}
	if len(os.Args) > 2 {
		if v, err := strconv.Atoi(os.Args[2]); err == nil && v > 0 {
			if v > 16 {
				v = 16
			}
			workers = v
		}
	}

	var shards [numShards]shard
	for s := range shards {
		shards[s].m = make(map[uint64]uint64, 1024)
	}

	// Pre-populate deterministic initial state across all shards.
	for w := 0; w < workers; w++ {
		wu := uint64(w)
		for k := uint64(0); k < initKeys; k++ {
			key := (k << 4) | wu
			val := mix64(key ^ 0x123456789abcdef0)
			shards[shardIndex(key)].m[key] = val
		}
	}

	workerAcc := make([]uint64, workers)
	var wg sync.WaitGroup
	wg.Add(workers)

	start := time.Now()
	for w := 0; w < workers; w++ {
		go func(wid int) {
			defer wg.Done()
			wu := uint64(wid)
			state := uint64(0x517cc1b727220a95) ^ ((wu + 1) * 0x9e3779b97f4a7c15)
			var acc uint64
			for i := 0; i < opsPerWorker; i++ {
				r1 := nextRand(&state)
				r2 := nextRand(&state)
				var localKey uint64
				if (r1 % 10) < 8 {
					localKey = (r1 >> 8) & 63
				} else {
					localKey = (r1 >> 8) & 4095
				}
				key := (localKey << 4) | wu
				sh := &shards[shardIndex(key)]
				op := r2 % 10
				if op < 7 {
					sh.mu.Lock()
					val, ok := sh.m[key]
					sh.mu.Unlock()
					if ok {
						acc ^= mix64(val ^ key)
					} else {
						acc ^= mix64(key ^ 0xdeadbeefcafebabe)
					}
				} else if op < 9 {
					newVal := r2 ^ (uint64(i) * 0x9e3779b97f4a7c15)
					sh.mu.Lock()
					sh.m[key] = newVal
					sh.mu.Unlock()
					acc += newVal
				} else {
					sh.mu.Lock()
					if (i & 1) == 0 {
						delete(sh.m, key)
						sh.mu.Unlock()
						acc ^= mix64(key ^ uint64(i))
					} else {
						nxt := sh.m[key] + 1
						sh.m[key] = nxt
						sh.mu.Unlock()
						acc += nxt
					}
				}
			}
			workerAcc[wid] = acc
		}(w)
	}
	wg.Wait()
	elapsed := time.Since(start)

	var workerXor uint64
	for _, a := range workerAcc {
		workerXor ^= a
	}
	var storeHash uint64
	var liveKeys uint64
	for s := range shards {
		for k, v := range shards[s].m {
			storeHash ^= mix64(k ^ mix64(v))
			liveKeys++
		}
	}
	checksum := mix64(workerXor ^ storeHash ^ (liveKeys * 0x9e3779b97f4a7c15))
	totalOps := workers * opsPerWorker

	fmt.Printf("RESULT sharded_kv checksum=%016x ops=%d elapsed_ns=%d shards=%d workers=%d live_keys=%d\n",
		checksum, totalOps, elapsed.Nanoseconds(), numShards, workers, liveKeys)
	fmt.Printf("CHECKSUM %016x\n", checksum)
}
