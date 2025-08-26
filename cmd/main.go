package main

import (
	"fmt"

	"github.com/jzavala-globant/go-testing-examples/fib"
)

func main() {
	res, err := fib.Fibonacci(-1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Result:", res)
}
