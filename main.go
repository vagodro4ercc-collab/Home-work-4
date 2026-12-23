package main

import "fmt"

func main() {
	x := 5
	updateNumber(&x)
	fmt.Println("updateNumber:", x)

	fmt.Println("fib(6):", fib(6))
}
func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}
func updateNumber(n *int) {

	*n = *n + 10
}
