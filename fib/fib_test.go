package fib

import "testing"

func TestFibonacci(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
		wantErr  bool
	}{
		{"Error_NegativeInputNotAllowed", -1, 0, true},
		{"zero", 0, 0, false},
		{"one", 1, 1, false},
		{"two", 2, 1, false},
		{"three", 3, 2, false},
		{"four", 4, 3, false},
		{"", 5, 5, false},
	}

	for _, test := range tests {
		result, err := Fibonacci(test.input)
		if (err != nil) != test.wantErr {
			t.Errorf("fibonacci(%d) returned an error: %v; wantErr %v", test.input, err, test.wantErr)
			continue
		}
		if result != test.expected {
			t.Errorf("fibonacci(%d) = %d; want %d", test.input, result, test.expected)
		}
	}
}
