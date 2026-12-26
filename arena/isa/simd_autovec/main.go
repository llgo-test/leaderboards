package main

import (
	"fmt"
	"math"
	"os"
	"time"
)

//go:noinline
func dotAutoVecF64(a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	n4 := n &^ 3
	a4 := a[:n4]
	b4 := b[:n4]
	var s0, s1, s2, s3 float64
	for i := 0; i < n4; i += 4 {
		sa := a4[i : i+4 : i+4]
		sb := b4[i : i+4 : i+4]
		s0 += sa[0] * sb[0]
		s1 += sa[1] * sb[1]
		s2 += sa[2] * sb[2]
		s3 += sa[3] * sb[3]
	}
	for i := n4; i < n; i++ {
		s0 += a[i] * b[i]
	}
	return (s0 + s1) + (s2 + s3)
}

//go:noinline
func dotAutoVecF32(a, b []float32) float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	n4 := n &^ 3
	a4 := a[:n4]
	b4 := b[:n4]
	var s0, s1, s2, s3 float32
	for i := 0; i < n4; i += 4 {
		sa := a4[i : i+4 : i+4]
		sb := b4[i : i+4 : i+4]
		s0 += sa[0] * sb[0]
		s1 += sa[1] * sb[1]
		s2 += sa[2] * sb[2]
		s3 += sa[3] * sb[3]
	}
	for i := n4; i < n; i++ {
		s0 += a[i] * b[i]
	}
	return (s0 + s1) + (s2 + s3)
}

//go:noinline
func saxpyAutoVecF32(alpha float32, x, y []float32) {
	n := len(x)
	if len(y) < n {
		n = len(y)
	}
	if n == 0 {
		return
	}
	_ = x[n-1]
	_ = y[n-1]
	for i := 0; i < n; i++ {
		y[i] = alpha*x[i] + y[i]
	}
}

//go:noinline
func sumAutoVecI32(a []int32) int32 {
	n := len(a)
	if n == 0 {
		return 0
	}
	_ = a[n-1]
	var sum int32
	for i := 0; i < n; i++ {
		sum += a[i]
	}
	return sum
}

//go:noinline
func asciiUpperAutoVec(dst, src []byte) int {
	n := len(src)
	if len(dst) < n {
		n = len(dst)
	}
	if n == 0 {
		return 0
	}
	_ = dst[n-1]
	_ = src[n-1]
	changed := 0
	for i := 0; i < n; i++ {
		c := src[i]
		if c >= 'a' && c <= 'z' {
			dst[i] = c - 32
			changed++
		} else {
			dst[i] = c
		}
	}
	return changed
}

func main() {
	const vecN = 16384
	const i32N = 65536
	const byteN = 65536
	const pad = 16
	iters := 4000
	if os.Getenv("BENCH_QUICK") == "1" {
		iters = 600
	}

	// Exact dyadic rationals keep FP32/FP64 results 100% bit-exact across FMA and non-FMA codegen.
	af64 := make([]float64, vecN+pad)
	bf64 := make([]float64, vecN+pad)
	af32 := make([]float32, vecN+pad)
	bf32 := make([]float32, vecN+pad)
	xf32 := make([]float32, vecN)
	yf32 := make([]float32, vecN)
	for i := 0; i < vecN+pad; i++ {
		af64[i] = 0.5 + float64(i&7)*0.25
		bf64[i] = 1.0 + float64((i*3)&7)*0.125
		af32[i] = 0.5 + float32(i&3)*0.25
		bf32[i] = 0.5 + float32((i*3)&3)*0.25
	}
	for i := 0; i < vecN; i++ {
		xf32[i] = 0.25 + float32(i&3)*0.25
		yf32[i] = float32(i & 7)
	}
	ints := make([]int32, i32N+pad)
	for i := 0; i < i32N+pad; i++ {
		ints[i] = int32((i*13)&127) - 64
	}
	srcBytes := make([]byte, byteN+pad)
	dstBytes := make([]byte, byteN)
	for i := 0; i < byteN+pad; i++ {
		srcBytes[i] = byte('A' + (i % 58))
	}

	// 1. FP64 dot product (sliding offset prevents LICM hoisting across iterations)
	t0 := time.Now()
	var sumF64 float64
	for k := 0; k < iters; k++ {
		off := k & 7
		sumF64 += dotAutoVecF64(af64[off:off+vecN], bf64[off:off+vecN])
	}
	dDot64 := time.Since(t0)
	cDot64 := math.Float64bits(sumF64)
	fmt.Printf("RESULT dot_f64 checksum=%016x ops=%d elapsed_ns=%d\n", cDot64, iters*vecN, dDot64.Nanoseconds())

	// 2. FP32 dot product
	t0 = time.Now()
	var sumF32 uint64
	for k := 0; k < iters; k++ {
		off := k & 7
		sumF32 += uint64(math.Float32bits(dotAutoVecF32(af32[off:off+vecN], bf32[off:off+vecN])))
	}
	dDot32 := time.Since(t0)
	cDot32 := sumF32
	fmt.Printf("RESULT dot_f32 checksum=%016x ops=%d elapsed_ns=%d\n", cDot32, iters*vecN, dDot32.Nanoseconds())

	// 3. SAXPY FP32
	t0 = time.Now()
	for k := 0; k < iters/4; k++ {
		saxpyAutoVecF32(0.5, xf32, yf32)
	}
	dSaxpy := time.Since(t0)
	cSaxpy := uint64(math.Float32bits(yf32[0])) ^ (uint64(math.Float32bits(yf32[vecN-1])) << 32)
	fmt.Printf("RESULT saxpy_f32 checksum=%016x ops=%d elapsed_ns=%d\n", cSaxpy, (iters/4)*vecN, dSaxpy.Nanoseconds())

	// 4. Int32 sum reduction
	t0 = time.Now()
	var sumI int32
	for k := 0; k < iters; k++ {
		off := k & 7
		sumI += sumAutoVecI32(ints[off : off+i32N])
	}
	dSumI := time.Since(t0)
	cSumI := uint64(uint32(sumI))
	fmt.Printf("RESULT sum_i32 checksum=%016x ops=%d elapsed_ns=%d\n", cSumI, iters*i32N, dSumI.Nanoseconds())

	// 5. Byte scan / ASCII uppercase
	t0 = time.Now()
	var totalChanged uint64
	for k := 0; k < iters/2; k++ {
		off := k & 7
		totalChanged += uint64(asciiUpperAutoVec(dstBytes, srcBytes[off:off+byteN]))
	}
	dASCII := time.Since(t0)
	cASCII := totalChanged ^ uint64(dstBytes[0]) ^ (uint64(dstBytes[byteN-1]) << 8)
	fmt.Printf("RESULT ascii_upper checksum=%016x ops=%d elapsed_ns=%d\n", cASCII, (iters/2)*byteN, dASCII.Nanoseconds())

	combined := cDot64 ^ cDot32 ^ cSaxpy ^ cSumI ^ cASCII
	fmt.Printf("CHECKSUM %016x\n", combined)
}
