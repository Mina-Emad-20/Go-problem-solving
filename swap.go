package piscine

func Swap(a *int, b *int) {
	var m int = *a
	*a = *b
	*b = m
}
