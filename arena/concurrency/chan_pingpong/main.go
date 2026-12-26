package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func runPingPong(n, buf int) uint64 {
	ch1 := make(chan uint64, buf)
	ch2 := make(chan uint64, buf)
	done := make(chan uint64, 1)

	go func() {
		var acc uint64
		for i := 0; i < n; i++ {
			v := <-ch1
			acc += v
			ch2 <- v + 1
		}
		done <- acc
	}()

	var sum uint64
	for i := 0; i < n; i++ {
		ch1 <- uint64(i + 1)
		sum += <-ch2
	}
	return sum ^ <-done
}

func runFanout(n int) uint64 {
	var wg sync.WaitGroup
	var total atomic.Uint64
	wg.Add(n)
	for i := 0; i < n; i++ {
		v := uint64(i + 1)
		go func(x uint64) {
			defer wg.Done()
			total.Add(x*3 + 1)
		}(v)
	}
	wg.Wait()
	return total.Load()
}

func runContention(workers, iters int) uint64 {
	var mu sync.Mutex
	var muCount uint64
	var atomCount atomic.Uint64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				mu.Lock()
				muCount++
				mu.Unlock()
				atomCount.Add(1)
			}
		}()
	}
	wg.Wait()
	return muCount*1000003 + atomCount.Load()
}

func main() {
	nPing := 200000
	nFanout := 20000
	nContIters := 80000
	if os.Getenv("BENCH_QUICK") == "1" {
		nPing = 30000
		nFanout = 4000
		nContIters = 15000
	}
	maxProcs := runtime.NumCPU()
	if maxProcs < 2 {
		maxProcs = 2
	}

	// 1. Unbuffered channel ping-pong with GOMAXPROCS=1
	runtime.GOMAXPROCS(1)
	t0 := time.Now()
	cP1 := runPingPong(nPing, 0)
	dP1 := time.Since(t0)
	fmt.Printf("RESULT chan_unbuf_p1 checksum=%016x ops=%d elapsed_ns=%d\n", cP1, nPing, dP1.Nanoseconds())

	// 2. Unbuffered channel ping-pong with GOMAXPROCS=N
	runtime.GOMAXPROCS(maxProcs)
	t0 = time.Now()
	cPN := runPingPong(nPing, 0)
	dPN := time.Since(t0)
	fmt.Printf("RESULT chan_unbuf_pn checksum=%016x ops=%d elapsed_ns=%d\n", cPN, nPing, dPN.Nanoseconds())

	// 3. Buffered(64) channel ping-pong with GOMAXPROCS=N
	t0 = time.Now()
	cBuf := runPingPong(nPing, 64)
	dBuf := time.Since(t0)
	fmt.Printf("RESULT chan_buf64_pn checksum=%016x ops=%d elapsed_ns=%d\n", cBuf, nPing, dBuf.Nanoseconds())

	// 4. Goroutine spawn & join fan-out
	t0 = time.Now()
	cFan := runFanout(nFanout)
	dFan := time.Since(t0)
	fmt.Printf("RESULT goroutine_fanout checksum=%016x ops=%d elapsed_ns=%d\n", cFan, nFanout, dFan.Nanoseconds())

	// 5. Mutex + atomic contention across 8 workers
	const workers = 8
	t0 = time.Now()
	cCont := runContention(workers, nContIters)
	dCont := time.Since(t0)
	fmt.Printf("RESULT mutex_atomic_contention checksum=%016x ops=%d elapsed_ns=%d\n",
		cCont, workers*nContIters, dCont.Nanoseconds())

	combined := cP1 ^ cPN ^ cBuf ^ cFan ^ cCont
	fmt.Printf("CHECKSUM %016x\n", combined)
}
