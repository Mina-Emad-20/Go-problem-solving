package piscine

func DivMod(a int, b int, div *int, mod *int) {
	var m int = a / b
	*div = m
	var t int = a % b

	*mod = t
}
