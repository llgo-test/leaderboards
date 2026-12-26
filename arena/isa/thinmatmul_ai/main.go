package main

import (
	"fmt"
	"math"
	"os"
	"time"
)

const (
	fnvOffset uint64 = 14695981039346656037
	fnvPrime  uint64 = 1099511628211
)

//go:noinline
func gemmF32(c, a, b []float32, m, k, n int) {
	_ = a[m*k-1]
	_ = b[k*n-1]
	_ = c[m*n-1]
	for i := 0; i < m; i++ {
		cRow := c[i*n : (i+1)*n]
		for j := 0; j < n; j++ {
			cRow[j] = 0
		}
		aRow := a[i*k : (i+1)*k]
		for kk := 0; kk < k; kk++ {
			aik := aRow[kk]
			bRow := b[kk*n : (kk+1)*n]
			for j := 0; j < n; j++ {
				cRow[j] += aik * bRow[j]
			}
		}
	}
}

//go:noinline
func relu2GateF32(dst, src []float32) {
	n := len(src)
	if len(dst) < n {
		n = len(dst)
	}
	if n == 0 {
		return
	}
	_ = dst[n-1]
	_ = src[n-1]
	for i := 0; i < n; i++ {
		x := src[i]
		if x > 0 {
			dst[i] = x * x
		} else {
			dst[i] = 0
		}
	}
}

//go:noinline
func softmaxRowsF32(dst, src []float32, rows, cols int) {
	_ = src[rows*cols-1]
	_ = dst[rows*cols-1]
	for r := 0; r < rows; r++ {
		sRow := src[r*cols : (r+1)*cols]
		dRow := dst[r*cols : (r+1)*cols]
		maxV := sRow[0]
		for c := 1; c < cols; c++ {
			if sRow[c] > maxV {
				maxV = sRow[c]
			}
		}
		var sum float32
		for c := 0; c < cols; c++ {
			e := float32(math.Exp(float64(sRow[c] - maxV)))
			dRow[c] = e
			sum += e
		}
		inv := float32(1.0) / sum
		for c := 0; c < cols; c++ {
			dRow[c] *= inv
		}
	}
}

func rowExpectationQ100(row []float32) int64 {
	var dot float64
	for c, v := range row {
		dot += float64(v) * float64(c+1)
	}
	return int64(math.Round(dot * 100.0))
}

func main() {
	m, k, n, gemmIters := 256, 512, 64, 16
	gateN, gateIters := 65536, 1000
	smRows, smCols, smIters := 1024, 256, 20

	quick := os.Getenv("BENCH_QUICK") == "1"
	if len(os.Args) > 1 && os.Args[1] == "quick" {
		quick = true
	}
	if quick {
		m, k, n, gemmIters = 128, 256, 32, 8
		gateN, gateIters = 16384, 250
		smRows, smCols, smIters = 256, 128, 10
	}

	// 1. Thin FP32 GEMM (exact dyadic rationals => bit-exact IEEE-754 across FMA/non-FMA)
	a := make([]float32, (m+8)*k)
	b := make([]float32, k*n)
	c := make([]float32, m*n)
	for r := 0; r < m+8; r++ {
		for kk := 0; kk < k; kk++ {
			a[r*k+kk] = float32(((r*7+kk*13)&15)-8) * 0.125
		}
	}
	for kk := 0; kk < k; kk++ {
		for j := 0; j < n; j++ {
			b[kk*n+j] = float32(((kk*11+j*5)&15)-8) * 0.125
		}
	}

	t0 := time.Now()
	iterHash := fnvOffset
	for it := 0; it < gemmIters; it++ {
		off := it & 7
		gemmF32(c, a[off*k:(off+m)*k], b, m, k, n)
		q := int64(c[(it*97)%(m*n)] * 64.0)
		iterHash = (iterHash ^ uint64(q)) * fnvPrime
	}
	dGemm := time.Since(t0)
	cGemm := fnvOffset
	for _, v := range c {
		q := int64(v * 64.0)
		cGemm = (cGemm ^ uint64(q)) * fnvPrime
	}
	cGemm ^= iterHash
	gemmOps := int64(2) * int64(m) * int64(k) * int64(n) * int64(gemmIters)
	fmt.Printf("RESULT gemm_f32 checksum=%016x ops=%d elapsed_ns=%d\n", cGemm, gemmOps, dGemm.Nanoseconds())

	// 2. Squared ReLU gate: max(0, x)^2
	gx := make([]float32, gateN+16)
	gy := make([]float32, gateN)
	for i := 0; i < gateN+16; i++ {
		gx[i] = float32(((i*19+5)&31)-16) * 0.25
	}
	t0 = time.Now()
	iterHash = fnvOffset
	for it := 0; it < gateIters; it++ {
		off := it & 7
		relu2GateF32(gy, gx[off:off+gateN])
		q := int64(gy[(it*131)%gateN] * 16.0)
		iterHash = (iterHash ^ uint64(q)) * fnvPrime
	}
	dRelu := time.Since(t0)
	cRelu := fnvOffset
	for _, v := range gy {
		q := int64(v * 16.0)
		cRelu = (cRelu ^ uint64(q)) * fnvPrime
	}
	cRelu ^= iterHash
	fmt.Printf("RESULT relu2_gate checksum=%016x ops=%d elapsed_ns=%d\n", cRelu, int64(gateIters)*int64(gateN), dRelu.Nanoseconds())

	// 3. Numerically stable row-wise Softmax
	sx := make([]float32, (smRows+8)*smCols)
	sy := make([]float32, smRows*smCols)
	for r := 0; r < smRows+8; r++ {
		for col := 0; col < smCols; col++ {
			sx[r*smCols+col] = float32(((r*17+col*13+3)&31)-16) * 0.25
		}
	}
	t0 = time.Now()
	iterHash = fnvOffset
	for it := 0; it < smIters; it++ {
		off := it & 7
		softmaxRowsF32(sy, sx[off*smCols:(off+smRows)*smCols], smRows, smCols)
		r := (it * 7) % smRows
		q := rowExpectationQ100(sy[r*smCols : (r+1)*smCols])
		iterHash = (iterHash ^ uint64(q)) * fnvPrime
	}
	dSoft := time.Since(t0)
	cSoft := fnvOffset
	for r := 0; r < smRows; r++ {
		q := rowExpectationQ100(sy[r*smCols : (r+1)*smCols])
		cSoft = (cSoft ^ uint64(q)) * fnvPrime
	}
	cSoft ^= iterHash
	fmt.Printf("RESULT softmax_rows checksum=%016x ops=%d elapsed_ns=%d\n", cSoft, int64(smIters)*int64(smRows)*int64(smCols), dSoft.Nanoseconds())

	combined := cGemm ^ cRelu ^ cSoft
	fmt.Printf("CHECKSUM %016x\n", combined)
}
