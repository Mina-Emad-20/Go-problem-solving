package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printInt(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	length := 0
	temp := n
	for temp > 0 {
		length++
		temp /= 10
	}

	digits := make([]rune, length)
	for i := length - 1; i >= 0; i-- {
		digits[i] = rune((n % 10) + '0')
		n /= 10
	}

	for i := 0; i < length; i++ {
		z01.PrintRune(digits[i])
	}
}
