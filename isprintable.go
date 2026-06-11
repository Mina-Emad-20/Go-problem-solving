package piscine

func IsPrintable(s string) bool {
	letter := []rune(s)
	for _, char := range letter {
		if !(char >= 32 && char <= 126) {
			return false
		}
	}
	return true
}
