package piscine

func SplitWhiteSpaces(s string) []string {
	var words []string
	start := -1

	for i, ch := range s {
		if ch == ' ' || ch == '\t' || ch == '\n' {
			if start != -1 {
				words = append(words, s[start:i])
				start = -1
			}
		} else {
			if start == -1 {
				start = i
			}
		}
	}

	if start != -1 {
		words = append(words, s[start:])
	}

	return words
}
