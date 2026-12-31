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
