package piscine

func Unmatch(a []int) int {
	for _, num := range a {
		count := 0
		for _, x := range a {
			if x == num {
				count++
			}
		}
		if count%2 == 1 {
			return num
		}
	}
	return -1
}
