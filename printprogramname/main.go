package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	path := os.Args[0]
	files := ""
	for _, r := range path {
		if r == '\\' || r == '/' {
			files = ""
		} else {
			files += string(r)
		}
	}
	for _, c := range files {
		z01.PrintRune(c)
	}
	z01.PrintRune('\n')
}
