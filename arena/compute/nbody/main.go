package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"time"
)

const (
	pi         = 3.141592653589793
	solarMass  = 4 * pi * pi
	daysPerYr  = 365.24
	defaultOps = 5000000
	quickOps   = 500000
)

type body struct {
	x, y, z    float64
	vx, vy, vz float64
	mass       float64
}

func initialBodies() [5]body {
	b := [5]body{
		{mass: solarMass},
		{
			x: 4.84143144246472090e+00, y: -1.16032004402742839e+00, z: -1.03622044471123109e-01,
			vx: 1.66007664274403694e-03 * daysPerYr, vy: 7.69901118419740425e-03 * daysPerYr, vz: -6.90460016972063023e-05 * daysPerYr,
			mass: 9.54791938424326609e-04 * solarMass,
		},
		{
			x: 8.34336671824457987e+00, y: 4.12479856412430479e+00, z: -4.03523417114321381e-01,
			vx: -2.76742510726862411e-03 * daysPerYr, vy: 4.99852801234917238e-03 * daysPerYr, vz: 2.30417297573763929e-05 * daysPerYr,
			mass: 2.85885980666130812e-04 * solarMass,
		},
		{
			x: 1.28943695621391310e+01, y: -1.51111514016986312e+01, z: -2.23307578892655734e-01,
			vx: 2.96460137564761618e-03 * daysPerYr, vy: 2.37847173959480950e-03 * daysPerYr, vz: -2.96589568540237556e-05 * daysPerYr,
			mass: 4.36624404335156298e-05 * solarMass,
		},
		{
			x: 1.53796971148509165e+01, y: -2.59193146099879641e+01, z: 1.79258772950371181e-01,
			vx: 2.68067772490389322e-03 * daysPerYr, vy: 1.62824170038242295e-03 * daysPerYr, vz: -9.51592254519715870e-05 * daysPerYr,
			mass: 5.15138902046611451e-05 * solarMass,
		},
	}
	var px, py, pz float64
	for i := range b {
		px += b[i].vx * b[i].mass
		py += b[i].vy * b[i].mass
		pz += b[i].vz * b[i].mass
	}
	b[0].vx = -px / solarMass
	b[0].vy = -py / solarMass
	b[0].vz = -pz / solarMass
	return b
}

//go:noinline
func advance(b *[5]body, dt float64) {
	for i := 0; i < 5; i++ {
		bi := &b[i]
		for j := i + 1; j < 5; j++ {
			bj := &b[j]
			dx := bi.x - bj.x
			dy := bi.y - bj.y
			dz := bi.z - bj.z
			d2 := dx*dx + dy*dy + dz*dz
			mag := dt / (d2 * math.Sqrt(d2))

			bi.vx -= dx * bj.mass * mag
			bi.vy -= dy * bj.mass * mag
			bi.vz -= dz * bj.mass * mag
			bj.vx += dx * bi.mass * mag
			bj.vy += dy * bi.mass * mag
			bj.vz += dz * bi.mass * mag
		}
	}
	for i := 0; i < 5; i++ {
		b[i].x += dt * b[i].vx
		b[i].y += dt * b[i].vy
		b[i].z += dt * b[i].vz
	}
}

func energy(b *[5]body) float64 {
	var e float64
	for i := 0; i < 5; i++ {
		bi := &b[i]
		e += 0.5 * bi.mass * (bi.vx*bi.vx + bi.vy*bi.vy + bi.vz*bi.vz)
		for j := i + 1; j < 5; j++ {
			bj := &b[j]
			dx := bi.x - bj.x
			dy := bi.y - bj.y
			dz := bi.z - bj.z
			e -= (bi.mass * bj.mass) / math.Sqrt(dx*dx+dy*dy+dz*dz)
		}
	}
	return e
}

func main() {
	n := defaultOps
	if os.Getenv("BENCH_QUICK") == "1" {
		n = quickOps
	}
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			n = v
		}
	}

	sys := initialBodies()
	e0 := energy(&sys)
	start := time.Now()
	for i := 0; i < n; i++ {
		advance(&sys, 0.01)
	}
	elapsed := time.Since(start)
	e1 := energy(&sys)

	chk := fmt.Sprintf("%.9f_%.9f", e0, e1)
	fmt.Printf("RESULT nbody checksum=%s ops=%d elapsed_ns=%d\n", chk, n, elapsed.Nanoseconds())
	fmt.Printf("CHECKSUM %s\n", chk)
}
