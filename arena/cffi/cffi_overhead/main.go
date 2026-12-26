package main

import (
	"fmt"
	"os"
	"time"
)

type benchHeader struct {
	Seed  uint64
	Mult  uint64
	Bias  uint64
	Flags uint64
}

func main() {
	nNoop := 4000000
	nScalars := 4000000
	nSliceCalls := 200000
	nCallbacks := 400000
	if os.Getenv("BENCH_QUICK") == "1" {
		nNoop = 400000
		nScalars = 400000
		nSliceCalls = 25000
		nCallbacks = 40000
	}

	// 1. Empty noop call
	bridgeResetNoop()
	t0 := time.Now()
	for i := 0; i < nNoop; i++ {
		bridgeNoop()
	}
	dNoop := time.Since(t0)
	cNoop := bridgeNoopCount()
	fmt.Printf("RESULT cffi_noop checksum=%016x ops=%d elapsed_ns=%d\n", cNoop, nNoop, dNoop.Nanoseconds())

	// 2. 6-scalar call (4 int64 + 2 float64)
	t0 = time.Now()
	var cScalars uint64
	for i := 0; i < nScalars; i++ {
		v := int64(i)
		cScalars ^= bridgeScalars(v, v+1, v*3, v+7, float64(i&1023), float64((i*3)&1023))
	}
	dScalars := time.Since(t0)
	fmt.Printf("RESULT cffi_scalars checksum=%016x ops=%d elapsed_ns=%d\n", cScalars, nScalars, dScalars.Nanoseconds())

	// 3. Struct + slice pointer handoff
	buf := make([]uint64, 64)
	for i := range buf {
		buf[i] = uint64(i)*131 + 17
	}
	hdr := benchHeader{
		Seed:  0x9e3779b97f4a7c15,
		Mult:  6364136223846793005,
		Bias:  1442695040888963407,
		Flags: 0x55aa,
	}
	t0 = time.Now()
	var cSlice uint64
	for i := 0; i < nSliceCalls; i++ {
		hdr.Seed = uint64(i) + 1
		cSlice ^= bridgeStructSlice(&hdr, buf)
	}
	dSlice := time.Since(t0)
	fmt.Printf("RESULT cffi_struct_slice checksum=%016x ops=%d elapsed_ns=%d\n", cSlice, nSliceCalls, dSlice.Nanoseconds())

	// 4. C -> Go -> C callback reentrancy
	t0 = time.Now()
	cCb := bridgeCallbackReentry(int64(nCallbacks), 0x123456789abcdef0)
	dCb := time.Since(t0)
	fmt.Printf("RESULT cffi_callback_reentry checksum=%016x ops=%d elapsed_ns=%d\n", cCb, nCallbacks, dCb.Nanoseconds())

	combined := cNoop ^ cScalars ^ cSlice ^ cCb
	fmt.Printf("CHECKSUM %016x\n", combined)
}
