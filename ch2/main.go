package main

import "math"
import "fmt"

func main() {
	ex03()
}

func ex03() {
	var b byte = 2 ^ 8 - 1
	b += 1
	var smallI int32 = math.MaxInt32
	fmt.Printf("smallI: %d\n", smallI)
	smallI += 1
	fmt.Printf("smallI: %d\n", smallI)
	var bigI uint64 = math.MaxUint64
	bigI += 1
	fmt.Printf("bigI: %d\n", bigI)
}
