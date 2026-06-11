package piscine

func IsNumeric(s string) bool {
	numb := []rune(s)
	for _, char := range numb {
		if !(char >= '0' && char <= '9') {
			return false
		}
	}
	return true
}
