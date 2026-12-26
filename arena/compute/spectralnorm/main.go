package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"time"
)

func evalA(i, j int) float64 {
	return 1.0 / float64(((i+j)*(i+j+1))/2+i+1)
}

//go:noinline
func times(dst, src []float64) {
	n := len(src)
	for i := 0; i < n; i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += evalA(i, j) * src[j]
		}
		dst[i] = sum
	}
}

//go:noinline
func timesTrans(dst, src []float64) {
	n := len(src)
	for i := 0; i < n; i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += evalA(j, i) * src[j]
		}
		dst[i] = sum
	}
}

func aTa(dst, tmp, src []float64) {
	times(tmp, src)
	timesTrans(dst, tmp)
}

func main() {
	n := 1500
	if os.Getenv("BENCH_QUICK") == "1" {
		n = 400
	}
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = v
		}
	}

	u := make([]float64, n)
	v := make([]float64, n)
	tmp := make([]float64, n)
	for i := range u {
		u[i] = 1.0
	}

	start := time.Now()
	for i := 0; i < 10; i++ {
		aTa(v, tmp, u)
		aTa(u, tmp, v)
	}
	var vBv, vv float64
	for i := 0; i < n; i++ {
		vBv += u[i] * v[i]
		vv += v[i] * v[i]
	}
	res := math.Sqrt(vBv / vv)
	elapsed := time.Since(start)

	chk := fmt.Sprintf("%.9f", res)
	fmt.Printf("RESULT spectralnorm checksum=%s ops=%d elapsed_ns=%d\n", chk, n*n*40, elapsed.Nanoseconds())
	fmt.Printf("CHECKSUM %s\n", chk)
}
