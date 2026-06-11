package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	input := os.Args

	for i := 1; i < len(input); i++ {
		for m := 0; m < len(input[i]); m++ {
			z01.PrintRune(rune(input[i][m]))
		}
		z01.PrintRune('\n')
	}
}
