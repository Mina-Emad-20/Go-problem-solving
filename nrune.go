package piscine

func NRune(s string, n int) rune {
	m := []rune(s)
	if n > len(m) || n < 1 {
		return 0
	}
	return m[n-1]
}
