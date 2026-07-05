package main

import (
	"embed"
	"fmt"
	"os"
)

//go:embed rights
var rights embed.FS

func main() {
	args := os.Args
	if len(args) != 2 {
		fmt.Println("this program requires exactly 1 command line argument")
	}

	lang := args[1]
	f := fmt.Sprintf("%s_rights.txt", lang)
	fmt.Printf("f: %s\n", f)
	b, err := rights.ReadFile(fmt.Sprintf("rights/%s", f))

	if err != nil {
		fmt.Printf("failed to read %s rights file\n", lang)
	}

	fmt.Print(string(b))
}
