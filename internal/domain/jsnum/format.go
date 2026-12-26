package jsnum

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Epsilon is Number.EPSILON.
const Epsilon = 0x1p-52

// Round is Math.round: halves go towards positive infinity.
func Round(x float64) float64 {
	f := math.Floor(x)
	if x-f >= 0.5 {
		f++
	}
	if f == 0 {
		return math.Copysign(0, x)
	}
	return f
}

// Imul is Math.imul.
func Imul(a, b int32) int32 { return a * b }

// ToInt32 is the conversion JavaScript's bitwise operators apply.
func ToInt32(x float64) int32 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	const two32 = 1 << 32
	m := math.Mod(math.Trunc(x), two32)
	if m < 0 {
		m += two32
	}
	return int32(uint32(m)) //nolint:gosec // wrapping is the point
}

// String is Number.prototype.toString.
func String(x float64) string {
	switch {
	case math.IsNaN(x):
		return "NaN"
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	case x == 0:
		return "0" // also for -0
	}
	if ax := math.Abs(x); ax >= 1e-6 && ax < 1e21 {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	// Go pads the exponent to two digits, JavaScript does not.
	mant, exp, _ := strings.Cut(strconv.FormatFloat(x, 'e', -1, 64), "e")
	return mant + "e" + exp[:1] + strings.TrimLeft(exp[1:], "0")
}

// ToFixed is Number.prototype.toFixed. Unlike strconv it rounds exact ties
// away from zero.
func ToFixed(x float64, digits int) string {
	if math.IsNaN(x) || math.Abs(x) >= 1e21 {
		return String(x)
	}
	if x == 0 {
		x = 0 // -0 prints without its sign
	}
	s := strconv.FormatFloat(x, 'f', digits, 64)
	// A tie is only possible when x*10^digits*2 is an integer, which for
	// a float64 needs few fractional bits; skip the exact check otherwise.
	if scaled := math.Abs(x) * math.Pow10(digits) * 2; scaled == math.Trunc(scaled) {
		r := new(big.Rat).SetFloat64(math.Abs(x))
		pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
		r.Mul(r, new(big.Rat).SetInt(pow))
		twice := new(big.Rat).Add(r, r)
		if twice.IsInt() && twice.Num().Bit(0) == 1 {
			n := new(big.Int).Add(twice.Num(), big.NewInt(1))
			n.Rsh(n, 1)
			s = new(big.Rat).SetFrac(n, pow).FloatString(digits)
			if x < 0 {
				s = "-" + s
			}
		}
	}
	return s
}

// Fixed is +x.toFixed(digits): x rounded to a number of decimals.
func Fixed(x float64, digits int) float64 {
	f, err := strconv.ParseFloat(ToFixed(x, digits), 64)
	if err != nil {
		return math.NaN()
	}
	return f
}
