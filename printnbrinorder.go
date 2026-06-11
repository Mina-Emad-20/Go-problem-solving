package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	var digits []int
	for n > 0 {
		d := n % 10
		digits = append(digits, d)
		n = n / 10
	}

	for i := 0; i < len(digits); i++ {
		for k := 0; k < len(digits)-1; k++ {
			if digits[k] > digits[k+1] {
				digits[k], digits[k+1] = digits[k+1], digits[k]
			}
		}
	}

	for _, d := range digits {
		z01.PrintRune(rune(d + '0'))
	}
}
