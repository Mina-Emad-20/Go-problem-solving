package piscine

func Compare(a, b string) int {
	firstStr := []rune(a)
	secondStr := []rune(b)

	for i := 0; i < len(firstStr) && i < len(secondStr); i++ {
		if firstStr[i] < secondStr[i] {
			return -1
		} else if firstStr[i] > secondStr[i] {
			return 1
		} else if len(firstStr) < len(secondStr) {
			return -1
		} else if len(firstStr) > len(secondStr) {
			return 1
		}
	}

	return 0
}
