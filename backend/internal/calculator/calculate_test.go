package calculator_test

import (
	"errors"
	"math"
	"testing"

	"github.com/dfiallo35/sezzle-calculator/backend/internal/calculator"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		a, b      float64
		want      float64
		wantErr   error
	}{
		{name: "addition", operation: "add", a: -1, b: 2.5, want: 1.5},
		{name: "subtraction order", operation: "subtract", a: 2, b: 7, want: -5},
		{name: "multiply by zero", operation: "multiply", a: 7, b: 0, want: 0},
		{name: "decimal multiplication", operation: "multiply", a: 1.5, b: 3, want: 4.5},
		{name: "division order", operation: "divide", a: 7, b: 2, want: 3.5},
		{name: "zero dividend", operation: "divide", a: 0, b: 2, want: 0},
		{name: "zero divisor", operation: "divide", a: 1, b: 0, wantErr: calculator.ErrDivisionByZero},
		{name: "negative zero divisor", operation: "divide", a: 1, b: math.Copysign(0, -1), wantErr: calculator.ErrDivisionByZero},
		{name: "overflow", operation: "multiply", a: math.MaxFloat64, b: 2, wantErr: calculator.ErrNonFiniteResult},
		{name: "negative base with integer exponent", operation: "power", a: -3, b: 3, want: -27},
		{name: "negative exponent", operation: "power", a: 2, b: -3, want: 0.125},
		{name: "zero raised to zero", operation: "power", a: 0, b: 0, want: 1},
		{name: "negative base with fractional exponent", operation: "power", a: -2, b: 0.5, wantErr: calculator.ErrInvalidOperationDomain},
		{name: "zero with negative exponent", operation: "power", a: 0, b: -1, wantErr: calculator.ErrInvalidOperationDomain},
		{name: "power overflow", operation: "power", a: 10, b: 309, wantErr: calculator.ErrNonFiniteResult},
		{name: "square root", operation: "sqrt", a: 0.25, want: 0.5},
		{name: "negative square root", operation: "sqrt", a: -1, wantErr: calculator.ErrInvalidOperationDomain},
		{name: "percentage", operation: "percentage", a: 15, b: 200, want: 30},
		{name: "negative percentage", operation: "percentage", a: -50, b: 9, want: -4.5},
		{name: "percentage without intermediate overflow", operation: "percentage", a: 100, b: 1e308, want: 1e308},
		{name: "subnormal amount", operation: "percentage", a: 100, b: math.SmallestNonzeroFloat64, want: math.SmallestNonzeroFloat64},
		{name: "subnormal percentage", operation: "percentage", a: math.SmallestNonzeroFloat64, b: 100, want: math.SmallestNonzeroFloat64},
		{name: "unknown operation", operation: "square", a: 1, b: 2, wantErr: calculator.ErrUnsupportedOperation},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := calculator.Calculate(test.operation, test.a, test.b)
			if !errors.Is(err, test.wantErr) || got != test.want {
				t.Fatalf("Calculate(%q, %v, %v) = (%v, %v), want (%v, %v)",
					test.operation, test.a, test.b, got, err, test.want, test.wantErr)
			}
		})
	}
}
