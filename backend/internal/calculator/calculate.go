package calculator

import (
	"errors"
	"math"
)

var (
	ErrUnsupportedOperation = errors.New("Unsupported operation.")
	ErrDivisionByZero       = errors.New("Cannot divide by zero.")
	ErrNonFiniteResult      = errors.New("The result is outside the finite numeric range.")
)

func Calculate(operation string, a, b float64) (float64, error) {
	var result float64
	switch operation {
	case "add":
		result = a + b
	case "subtract":
		result = a - b
	case "multiply":
		result = a * b
	case "divide":
		if b == 0 {
			return 0, ErrDivisionByZero
		}
		result = a / b
	default:
		return 0, ErrUnsupportedOperation
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, ErrNonFiniteResult
	}
	return result, nil
}
