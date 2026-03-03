package main

import (
	"errors"
	"fmt"
)

func add(a int, b int) int {
	sum := a + b
	return sum
}

func calculate(a, b int) (int, int) {
	return a, b
}
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}
func rectangle(l float64, w float64) float64 {
	area := l * w
	return area
}
func sumAll(nums ...int) int {
	total := 0
	for i := 0; i < len(nums); i++ {
		total += nums[i]
	}
	return total
}

func increment(n *int) {
	*n = *n + 1
}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}
func apply(f func(a int, b int) int) int {
	return f(5, 5)
}
func main() {
	fmt.Println("Add:", add(5, 3))
	sum, diff := calculate(10, 5)
	fmt.Println("Sum:", sum, "Diff:", diff)
	result, err := divide(10, 0)
	fmt.Println(result, err)
	fmt.Println("Rectangle:", rectangle(5, 4))
	fmt.Println("SumAll:", sumAll(1, 2, 3, 4))
	x := 10
	increment(&x)
	fmt.Println("Increment:", x)

	c := counter()
	fmt.Println(c())
	fmt.Println(c())
	fmt.Println("Factorial:", factorial(5))
	var multiply = func(a int, b int) int {
		return a * b
	}
	fmt.Println(multiply(2, 3))
	fmt.Println(apply(add))
}
