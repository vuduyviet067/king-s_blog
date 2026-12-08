// Package money provides the VND value type shared by the shop modules.
// Amounts are whole dong stored as int64; floats are never used for money.
package money

import (
	"errors"
	"strconv"
	"strings"
)

// ErrNegative is returned when constructing a negative amount.
var ErrNegative = errors.New("money: amount must not be negative")

// VND is an amount of Vietnamese dong (no minor unit).
type VND int64

// NewVND returns a non-negative amount.
func NewVND(amount int64) (VND, error) {
	if amount < 0 {
		return 0, ErrNegative
	}
	return VND(amount), nil
}

// Add returns v + o.
func (v VND) Add(o VND) VND { return v + o }

// Mul returns v * qty.
func (v VND) Mul(qty int) VND { return v * VND(qty) }

// Int64 returns the raw amount for persistence.
func (v VND) Int64() int64 { return int64(v) }

// String formats the amount the Vietnamese way, e.g. "1.250.000 ₫".
func (v VND) String() string {
	n := int64(v)
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	return sign + b.String() + " ₫"
}
