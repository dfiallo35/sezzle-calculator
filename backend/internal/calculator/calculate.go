package calculator

import (
	"errors"
	"math"
)

var (
	ErrUnsupportedOperation   = errors.New("Unsupported operation.")
	ErrDivisionByZero         = errors.New("Cannot divide by zero.")
	ErrInvalidOperationDomain = errors.New("The operation is undefined for these operands.")
	ErrNonFiniteResult        = errors.New("The result is outside the finite numeric range.")
)

func calculateForDisplay(operation string, a, b float64) (result float64, scientific string, err error) {
	result, err = Calculate(operation, a, b)
	if operation == "power" && (err == ErrNonFiniteResult || (err == nil && result == 0 && a != 0)) {
		return 0, powerNotation(a, b), nil
	}
	return result, "", err
}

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
	case "power":
		if (a < 0 && b != math.Trunc(b)) || (a == 0 && b < 0) {
			return 0, ErrInvalidOperationDomain
		}
		result = math.Pow(a, b)
	case "sqrt":
		if a < 0 {
			return 0, ErrInvalidOperationDomain
		}
		result = math.Sqrt(a)
	case "percentage":
		// Scale the larger operand first to avoid underflow when the other operand is subnormal.
		if math.Abs(a) >= math.Abs(b) {
			result = (a / 100) * b
		} else {
			result = a * (b / 100)
		}
	default:
		return 0, ErrUnsupportedOperation
	}
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, ErrNonFiniteResult
	}
	return result, nil
}
