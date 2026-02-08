package main

import "fmt"

func main() {
	ex02()
}

func ex02() {
	message := "Hi 👨 and 👩"
	lenMessage := len(message)
	fmt.Printf("lenMessage: %d\n", lenMessage)

	runes := []rune(message)
	fmt.Println(runes)

	fmt.Printf("fourth rune: %s\n", string(runes[3]))
}
