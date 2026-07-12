package main

import (
	"fmt"
)

func main() {
	out := make([]string, 10)
	for i := 0; i < 5; i++ {
		out = append(out, "foo")
	}
	fmt.Printf("out: %v\n", out)
}
