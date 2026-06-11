package piscine

func UltimateDivMod(a *int, b *int) {
	var oldVal int = *a / *b
	var oldVal2 int = *a % *b
	*a = oldVal
	*b = oldVal2
}
