package main

import "fmt"

func main() {
	x := 5
	updateNumber(&x)
	fmt.Println("updateNumber:", x)

	fmt.Println("fib(6):", fib(6))

	res := 22
	fmt.Println(reverseInteger, "res:", res)

	myFunc()
	fmt.Println(myFunc)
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

func first() {

	defer func() {
		err := recover()
		if err != nil {
			fmt.Println("panika", err)
		}
	}()

	second()
}

func second() {
	third()
}

func third() {
	panic("slomal")
}

func myFunc() {
	first()
	fmt.Println("rabotaet")
}

func reverseInteger(n int) int {
	var res int

	for n != 0 {
		lastDigit := n % 10
		res = res*10 + lastDigit
		n = n / 10
	}

	return res
}
