package fib

import "fmt"

// Fibonacci calculates the nth Fibonacci number.
func Fibonacci(n int) (int, error) {
	if n < 0 {
		return 0, fmt.Errorf("negative input: %d", n)
	} else if n == 0 {
		return 0, nil
	} else if n == 1 {
		return 1, nil
	}
	result, _ := Fibonacci(n - 1)
	result2, _ := Fibonacci(n - 2)
	return result + result2, nil
}
