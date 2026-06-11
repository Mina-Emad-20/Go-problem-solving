package piscine

func IterativeFactorial(nb int) int {
	initVlaue := 0
	if nb < 0 {
		return initVlaue
	}
	result := 1
	for i := 1; i <= nb; i++ {
		result *= i
		if result < 0 {
			return 0
		}
	}
	return result
}
