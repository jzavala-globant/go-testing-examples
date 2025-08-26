package integration

import (
	"fmt"
	"testing"

	"github.com/cucumber/godog"
	"github.com/jzavala-globant/go-testing-examples/fib"
)

type fibonacciFeature struct {
	input  int
	result int
	err    error
}

var myObj fibonacciFeature

func InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Given(`^the input (\-*(\d+))$`, setInputValue)
	ctx.When(`^we call fibonacci function$`, callFibonacci)
	ctx.Then(`^the response is an error$`, checkError)
	ctx.Then(`^the response is (\d+)$`, checkResponse)
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"."},
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("Integration tests failed")
	}
}

func setInputValue(arg1 int) error {
	myObj.input = arg1
	return nil
}

func callFibonacci() error {
	myObj.result, myObj.err = fib.Fibonacci(myObj.input)
	return nil
}

func checkError() error {
	if myObj.err == nil {
		return fmt.Errorf("expected error but got success: %d", myObj.result)
	}
	return nil
}

func checkResponse(arg1 int) error {
	if myObj.err != nil {
		return fmt.Errorf("expected success but got error: %v", myObj.err)
	}
	if myObj.result != arg1 {
		return fmt.Errorf("expected %d but got %d", arg1, myObj.result)
	}
	return nil
}
