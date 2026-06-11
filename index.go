package piscine

func Index(s string, toFind string) int {
	letterOne := []rune(s)
	letterTwo := []rune(toFind)

	for i := 0; i <= len(letterOne)-len(letterTwo); i++ {
		counter := len(toFind)
		for k := 0; k < len(letterTwo); k++ {
			if letterOne[i+k] == letterTwo[k] {
				counter--
			} else {
				break
			}
		}
		if counter == 0 {
			return i
		}
	}

	return -1
}
