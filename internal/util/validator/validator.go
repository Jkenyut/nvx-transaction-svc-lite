package validator

import (
	"quest1/internal/constant"
	"strings"

	"github.com/shopspring/decimal"
)

func RequiredString(v string) bool {
	return strings.TrimSpace(v) != ""
}

func GreaterThanZero(v float64) bool {
	return v > 0
}

func IsPositiveTwoDecimal(v decimal.Decimal) bool {
	if v.Exponent() < -2 {
		return false
	}

	if v.LessThanOrEqual(decimal.Zero) {
		return false
	}

	return true
}

func IsCurrency(v string) bool {
	return v == constant.CurrencyIDR
}
