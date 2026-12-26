package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type node struct {
	left, right *node
}

func makeTree(depth int) *node {
	if depth <= 0 {
		return &node{}
	}
	return &node{
		left:  makeTree(depth - 1),
		right: makeTree(depth - 1),
	}
}

func checkTree(n *node) int64 {
	if n.left == nil {
		return 1
	}
	return 1 + checkTree(n.left) + checkTree(n.right)
}

func main() {
	maxDepth := 16
	if os.Getenv("BENCH_QUICK") == "1" {
		maxDepth = 13
	}
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v >= 6 {
			maxDepth = v
		}
	}
	const minDepth = 4
	stretchDepth := maxDepth + 1

	start := time.Now()
	var total int64
	total += checkTree(makeTree(stretchDepth))
	longLived := makeTree(maxDepth)

	for depth := minDepth; depth <= maxDepth; depth += 2 {
		iterations := 1 << uint(maxDepth-depth+minDepth)
		var check int64
		for i := 0; i < iterations; i++ {
			check += checkTree(makeTree(depth))
		}
		total += check
	}
	total += checkTree(longLived)
	elapsed := time.Since(start)

	fmt.Printf("RESULT binarytrees checksum=%d ops=%d elapsed_ns=%d\n", total, total, elapsed.Nanoseconds())
	fmt.Printf("CHECKSUM %d\n", total)
}
