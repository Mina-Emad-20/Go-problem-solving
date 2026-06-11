package piscine

import "github.com/01-edu/z01"

func PrintComb() {
	for i := '0'; i <= '7'; i++ {
		for k := i; k <= '8'; k++ {
			if i < k {
				for l := k; l <= '9'; l++ {
					if k < l {
						z01.PrintRune(i)
						z01.PrintRune(k)
						z01.PrintRune(l)
						if !(i == '7' && k == '8' && l == '9') {
							z01.PrintRune(',')
							z01.PrintRune(' ')
						}
					}
				}
			}
		}
	}
	z01.PrintRune('\n')
}
