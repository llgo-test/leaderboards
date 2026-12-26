package main

import (
	"fmt"
	"os"
	"reflect"
	"time"
)

const stepMul uint64 = 6364136223846793005

//go:noinline
func stepDirect(acc, x uint64) uint64 {
	return acc*stepMul + x + 1
}

var indirectFn func(uint64, uint64) uint64 = stepDirect

//go:noinline
func runNonEscapeClosure(n int, fn func(uint64, uint64) uint64) uint64 {
	var acc uint64 = 1
	for i := 0; i < n; i++ {
		acc = fn(acc, uint64(i))
	}
	return acc
}

var escapedClosures []func(uint64, uint64) uint64

//go:noinline
func makeEscapedClosure(bias1, bias2 uint64) func(uint64, uint64) uint64 {
	return func(acc, x uint64) uint64 {
		return acc*stepMul + x + bias1 + bias2
	}
}

type monoStepper interface {
	Step(acc, x uint64) uint64
}

type monoImpl struct{ k uint64 }

//go:noinline
func (m *monoImpl) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

type megaStepper interface {
	Step(acc, x uint64) uint64
}

type mega0 struct{ k uint64 }
type mega1 struct{ k uint64 }
type mega2 struct{ k uint64 }
type mega3 struct{ k uint64 }
type mega4 struct{ k uint64 }
type mega5 struct{ k uint64 }
type mega6 struct{ k uint64 }
type mega7 struct{ k uint64 }

//go:noinline
func (m *mega0) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega1) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega2) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega3) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega4) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega5) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega6) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func (m *mega7) Step(acc, x uint64) uint64 { return acc*stepMul + x + m.k }

//go:noinline
func runMonoIface(n int, s monoStepper) uint64 {
	var acc uint64 = 1
	for i := 0; i < n; i++ {
		acc = s.Step(acc, uint64(i))
	}
	return acc
}

//go:noinline
func runMegaIface(n int, table []megaStepper) uint64 {
	var acc uint64 = 1
	mask := len(table) - 1
	for i := 0; i < n; i++ {
		acc = table[i&mask].Step(acc, uint64(i))
	}
	return acc
}

func main() {
	n := 20000000
	nReflect := 200000
	if os.Getenv("BENCH_QUICK") == "1" {
		n = 2000000
		nReflect = 20000
	}

	// 1. Direct call
	t0 := time.Now()
	var cDirect uint64 = 1
	for i := 0; i < n; i++ {
		cDirect = stepDirect(cDirect, uint64(i))
	}
	dDirect := time.Since(t0)
	fmt.Printf("RESULT direct checksum=%016x ops=%d elapsed_ns=%d\n", cDirect, n, dDirect.Nanoseconds())

	// 2. Indirect function pointer
	t0 = time.Now()
	var cFuncPtr uint64 = 1
	fn := indirectFn
	for i := 0; i < n; i++ {
		cFuncPtr = fn(cFuncPtr, uint64(i))
	}
	dFuncPtr := time.Since(t0)
	fmt.Printf("RESULT func_ptr checksum=%016x ops=%d elapsed_ns=%d\n", cFuncPtr, n, dFuncPtr.Nanoseconds())

	// 3. Non-escaping closure
	var b1, b2 uint64 = 3, 4
	t0 = time.Now()
	cNonEsc := runNonEscapeClosure(n, func(acc, x uint64) uint64 {
		return acc*stepMul + x + b1 + b2
	})
	dNonEsc := time.Since(t0)
	fmt.Printf("RESULT closure_nonescape checksum=%016x ops=%d elapsed_ns=%d\n", cNonEsc, n, dNonEsc.Nanoseconds())

	// 4. Escaping closure stored in package slice
	escapedClosures = append(escapedClosures[:0], makeEscapedClosure(5, 6))
	t0 = time.Now()
	var cEsc uint64 = 1
	efn := escapedClosures[0]
	for i := 0; i < n; i++ {
		cEsc = efn(cEsc, uint64(i))
	}
	dEsc := time.Since(t0)
	fmt.Printf("RESULT closure_escape checksum=%016x ops=%d elapsed_ns=%d\n", cEsc, n, dEsc.Nanoseconds())

	// 5. Monomorphic interface
	var mono monoStepper = &monoImpl{k: 3}
	t0 = time.Now()
	cMono := runMonoIface(n, mono)
	dMono := time.Since(t0)
	fmt.Printf("RESULT iface_mono checksum=%016x ops=%d elapsed_ns=%d\n", cMono, n, dMono.Nanoseconds())

	// 6. Megamorphic interface (8 distinct concrete types in deterministic pseudo-random table)
	impls := [8]megaStepper{
		&mega0{k: 1}, &mega1{k: 2}, &mega2{k: 3}, &mega3{k: 4},
		&mega4{k: 5}, &mega5{k: 6}, &mega6{k: 7}, &mega7{k: 8},
	}
	table := make([]megaStepper, 4096)
	var rng uint64 = 0x123456789abcdef0
	for i := range table {
		rng = rng*stepMul + 1442695040888963407
		table[i] = impls[(rng>>61)&7]
	}
	t0 = time.Now()
	cMega := runMegaIface(n, table)
	dMega := time.Since(t0)
	fmt.Printf("RESULT iface_mega checksum=%016x ops=%d elapsed_ns=%d\n", cMega, n, dMega.Nanoseconds())

	// 7. reflect.Value.Call (Go/LLGo track; verified across Go compilers via subcase checksum)
	rv := reflect.ValueOf(stepDirect)
	args := []reflect.Value{reflect.ValueOf(uint64(1)), reflect.ValueOf(uint64(0))}
	t0 = time.Now()
	var cReflect uint64 = 1
	for i := 0; i < nReflect; i++ {
		args[0] = reflect.ValueOf(cReflect)
		args[1] = reflect.ValueOf(uint64(i))
		cReflect = rv.Call(args)[0].Uint()
	}
	dReflect := time.Since(t0)
	fmt.Printf("RESULT reflect_call checksum=%016x ops=%d elapsed_ns=%d\n", cReflect, nReflect, dReflect.Nanoseconds())

	combined := cDirect ^ cFuncPtr ^ cNonEsc ^ cEsc ^ cMono ^ cMega
	fmt.Printf("CHECKSUM %016x\n", combined)
}
