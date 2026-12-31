package calculator

import (
	"fmt"
	"math"
	"math/big"
	"strings"
)

// powerNotation keeps the decimal exponent separate so intermediate powers stay finite.
// The extra precision preserves the displayed digits even after a large number of multiplications.
func powerNotation(base, power float64) string {
	const precision = 1152
	whole, fraction := math.Modf(power)
	remaining, _ := big.NewFloat(math.Abs(whole)).Int(nil)
	coefficient := new(big.Float).SetPrec(precision).SetInt64(1)
	factor := new(big.Float).SetPrec(precision).SetFloat64(math.Abs(base))
	if whole < 0 {
		factor.Quo(coefficient, factor)
	}
	exponent := new(big.Int)
	factorExponent := big.NewInt(normalizeDecimal(factor))

	for remaining.Sign() > 0 {
		if remaining.Bit(0) == 1 {
			coefficient.Mul(coefficient, factor)
			exponent.Add(exponent, factorExponent)
			exponent.Add(exponent, big.NewInt(normalizeDecimal(coefficient)))
		}
		remaining.Rsh(remaining, 1)
		if remaining.Sign() > 0 {
			factor.Mul(factor, factor)
			factorExponent.Lsh(factorExponent, 1)
			factorExponent.Add(factorExponent, big.NewInt(normalizeDecimal(factor)))
		}
	}

	if fraction != 0 {
		mantissa, binaryExponent := math.Frexp(math.Abs(base))
		log := fraction * (math.Log10(mantissa) + float64(binaryExponent)*math.Log10(2))
		decimalExponent := math.Floor(log)
		coefficient.Mul(coefficient, big.NewFloat(math.Pow(10, log-decimalExponent)))
		exponent.Add(exponent, big.NewInt(int64(decimalExponent)+normalizeDecimal(coefficient)))
	}

	digits := strings.TrimRight(strings.TrimRight(coefficient.Text('f', 11), "0"), ".")
	if digits == "10" {
		digits = "1"
		exponent.Add(exponent, big.NewInt(1))
	}
	if base < 0 && math.Mod(power, 2) != 0 {
		digits = "-" + digits
	}
	return fmt.Sprintf("%se%+d", digits, exponent)
}

func normalizeDecimal(coefficient *big.Float) (exponent int64) {
	one := big.NewFloat(1)
	ten := big.NewFloat(10)
	for coefficient.Cmp(ten) >= 0 {
		coefficient.Quo(coefficient, ten)
		exponent++
	}
	for coefficient.Cmp(one) < 0 {
		coefficient.Mul(coefficient, ten)
		exponent--
	}
	return exponent
}
