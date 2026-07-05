package main

import "fmt"

//go:generate stringer -type=Direction

func main() {
	fmt.Println(North.String())
}
