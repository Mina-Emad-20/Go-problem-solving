package piscine

func AlphaCount(s string) int {
	count := 0
	for _, m := range s {
		if (m >= 'A' && m <= 'Z') || (m >= 'a' && m <= 'z') {
			count++
		}
	}
	return count
}
