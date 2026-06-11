package piscine

func IsUpper(s string) bool {
	letter := []rune(s)

	for _, char := range letter {
		if !(char >= 'A' && char <= 'Z') {
			return false
		}
	}
	return true
}
