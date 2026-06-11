package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	totalLen := 0
	for i := 0; i < len(args); i++ {
		totalLen += len(args[i])
		if i < len(args)-1 {
			totalLen++
		}
	}

	result := make([]byte, totalLen)

	pos := 0
	for i := 0; i < len(args); i++ {
		for j := 0; j < len(args[i]); j++ {
			result[pos] = args[i][j]
			pos++
		}
		if i < len(args)-1 {
			result[pos] = '\n'
			pos++
		}
	}

	return string(result)
}
