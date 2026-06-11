package piscine

func ToLower(s string) string {
	letter := []rune(s)
	for i, char := range letter {
		if char >= 'A' && char <= 'Z' {
			letter[i] += 32
		}
	}
	return string(letter)
}
