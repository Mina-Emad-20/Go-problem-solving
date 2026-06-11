package piscine

func IsLower(s string) bool {
	letter := []rune(s)
	for _, char := range letter {
		if !(char >= 'a' && char <= 'z') {
			return false
		}
	}
	return true
}
