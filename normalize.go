package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

func NormalizeNumber(number json.Number) (string, error) {
	raw := string(number)
	if raw == "" {
		return "", fmt.Errorf("empty number")
	}
	rat, ok := new(big.Rat).SetString(raw)
	if !ok {
		return "", fmt.Errorf("invalid number %q", raw)
	}
	if rat.Sign() == 0 {
		return "0", nil
	}
	return ratToDecimal(rat)
}

func ratToDecimal(rat *big.Rat) (string, error) {
	numerator := new(big.Int).Set(rat.Num())
	denominator := new(big.Int).Set(rat.Denom())

	sign := ""
	if numerator.Sign() < 0 {
		sign = "-"
		numerator.Abs(numerator)
	}

	two := big.NewInt(2)
	five := big.NewInt(5)
	twos := 0
	fives := 0
	remainder := new(big.Int)

	for {
		remainder.Mod(denominator, two)
		if remainder.Sign() != 0 {
			break
		}
		denominator.Quo(denominator, two)
		twos++
	}
	for {
		remainder.Mod(denominator, five)
		if remainder.Sign() != 0 {
			break
		}
		denominator.Quo(denominator, five)
		fives++
	}
	if denominator.Cmp(big.NewInt(1)) != 0 {
		return "", fmt.Errorf("number is not a finite decimal")
	}

	scale := twos
	if fives > scale {
		scale = fives
	}
	factor := new(big.Int).Exp(two, big.NewInt(int64(scale-twos)), nil)
	factor.Mul(factor, new(big.Int).Exp(five, big.NewInt(int64(scale-fives)), nil))
	numerator.Mul(numerator, factor)

	digits := numerator.String()
	if scale == 0 {
		return sign + digits, nil
	}
	if len(digits) <= scale {
		digits = strings.Repeat("0", scale-len(digits)+1) + digits
	}
	cut := len(digits) - scale
	integer := digits[:cut]
	fraction := strings.TrimRight(digits[cut:], "0")
	if fraction == "" {
		return sign + integer, nil
	}
	return sign + integer + "." + fraction, nil
}
