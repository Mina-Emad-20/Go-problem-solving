package main

import "fmt"

func divide(a int, b int) (int, int) {
	qoutation := a / b
	remainder := a % b
	return qoutation, remainder
}

func calculate(a int, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return
}

func add(a int, b int) int {
	return a + b
}

func main() {
	sum := add(10, 30)
	fmt.Println(sum)

	s, b := calculate(3, 2)
	fmt.Println("sum is ", s)
	fmt.Println("product is ", b)

	q, r := divide(31, 10)
	fmt.Println("the qoutation is ", q)
	fmt.Println("the remainder is ", r)
}
