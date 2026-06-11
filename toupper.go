package piscine

func ToUpper(s string) string {
	letter := []rune(s)
	for i, char := range letter {
		if char >= 'a' && char <= 'z' {
			letter[i] -= 32
		}
	}
	return string(letter)
}
