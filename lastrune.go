package piscine

func LastRune(s string) rune {
	lastLetter := rune(s[len(s)-1])
	return lastLetter
}
