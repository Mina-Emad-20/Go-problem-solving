package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0

	for _, r := range s {
		if r == '-' && result == 0 {
			sign = -1
		}
		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		}
	}
	return sign * result
}
