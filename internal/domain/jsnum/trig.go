// Package jsnum reproduces the number semantics of the JavaScript engine
// Xdraw runs on: the exact results of Chromium's Math functions and the
// exact text of its number formatting.
//
// Hand-drawn shapes consume a seeded random stream, and how much of it they
// consume depends on comparisons between computed coordinates. One differing
// last bit can therefore change a whole drawing, so the port cannot use the
// standard math package: it rounds differently from Chromium for a fifth to a
// half of all inputs.
//
// Chromium's transcendental functions return the float64 nearest to the true
// value. That makes the target a mathematical definition rather than an
// algorithm: each function here computes its result in double-double precision
// and rounds once. (Older V8s, such as the one in Node 22, and other browsers
// are off by one unit in the last place now and then.)
package jsnum

import "math"

// π/2 as a sum of four numbers. The first three have 33 bits, so that their
// products with |k| < 2^20 are exact.
const (
	pio2a = 1.57079632673412561417e+00
	pio2b = 6.07710050630396597660e-11
	pio2c = 2.02226624871116645580e-21
	pio2d = 8.47842766036889956997e-32

	// maxReduce is the largest magnitude the split above can reduce exactly.
	maxReduce = 1 << 20
)

// dd is an unevaluated sum of two float64s, hi carrying the rounded value.
type dd struct{ hi, lo float64 }

func twoSum(a, b float64) dd {
	s := a + b
	bb := s - a
	return dd{s, (a - (s - bb)) + (b - bb)}
}

func fastTwoSum(a, b float64) dd {
	s := a + b
	return dd{s, b - (s - a)}
}

func (a dd) add(b dd) dd {
	s := twoSum(a.hi, b.hi)
	return fastTwoSum(s.hi, s.lo+(a.lo+b.lo))
}

func (a dd) mul(b dd) dd {
	p := a.hi * b.hi
	e := math.FMA(a.hi, b.hi, -p)
	return fastTwoSum(p, e+(float64(a.hi*b.lo)+float64(a.lo*b.hi)))
}

func (a dd) neg() dd { return dd{-a.hi, -a.lo} }

func (a dd) div(b dd) dd {
	q := a.hi / b.hi
	r := a.add(b.mul(dd{q, 0}).neg())
	return fastTwoSum(q, r.hi/b.hi)
}

func (a dd) sqrt() dd {
	q := math.Sqrt(a.hi)
	r := a.add(dd{q, 0}.mul(dd{q, 0}).neg())
	return fastTwoSum(q, r.hi/(2*q))
}

// reduce returns x - k*π/2 with |result| <= π/4, and k mod 4.
func reduce(x float64) (dd, int) {
	k := math.RoundToEven(x * (2 / math.Pi))
	r := twoSum(x-float64(k*pio2a), -float64(k*pio2b))
	r = r.add(dd{-float64(k * pio2c), -float64(k * pio2d)})
	return r, int(int64(k) & 3)
}

// invFact[i] is 1/(i+2)! in double-double precision.
var invFact = func() [24]dd {
	var out [24]dd
	f := dd{1, 0}
	for i := range out {
		n := float64(i + 2)
		// Long division of a double-double by a small integer.
		q := f.hi / n
		r := math.FMA(-q, n, f.hi) + f.lo
		f = fastTwoSum(q, r/n)
		out[i] = f
	}
	return out
}()

// kernel returns sin(r) and cos(r) for |r| <= π/4.
func kernel(r dd) (sin, cos dd) {
	z := r.mul(r)
	// The highest terms are below 2^-60 of the result: plain floats suffice.
	s, c := 0.0, 0.0
	for i := 21; i >= 13; i -= 2 {
		s = invFact[i-2].hi - float64(z.hi*s)
		c = invFact[i-1].hi - float64(z.hi*c)
	}
	ps, pc := dd{s, 0}, dd{c, 0}
	for i := 11; i >= 3; i -= 2 {
		ps = invFact[i-2].add(z.mul(ps).neg())
		pc = invFact[i-1].add(z.mul(pc).neg())
	}
	pc = invFact[0].add(z.mul(pc).neg())
	return r.add(r.mul(z).mul(ps).neg()), dd{1, 0}.add(z.mul(pc).neg())
}

// sincos returns the sine and cosine of |x| < maxReduce.
func sincos(x float64) (sin, cos dd) {
	r, q := reduce(x)
	s, c := kernel(r)
	switch q {
	case 1:
		return c, s.neg()
	case 2:
		return s.neg(), c.neg()
	case 3:
		return c.neg(), s
	default:
		return s, c
	}
}

// special reports arguments left to the standard library: those with an exact
// or undefined result, and those too large to reduce, which no drawing has.
func special(x float64) bool {
	return x == 0 || !(math.Abs(x) < maxReduce)
}

// tiny is the magnitude under which sin, tan, asin and atan round to within
// one unit of their argument, too close for the double-double terms to matter.
const tiny = 0x1p-300

// Sin is Math.sin.
func Sin(x float64) float64 {
	if special(x) || math.Abs(x) < tiny {
		return math.Sin(x)
	}
	s, _ := sincos(x)
	return s.hi
}

// Cos is Math.cos.
func Cos(x float64) float64 {
	if special(x) {
		return math.Cos(x)
	}
	_, c := sincos(x)
	return c.hi
}

// Tan is Math.tan.
func Tan(x float64) float64 {
	if special(x) || math.Abs(x) < tiny {
		return math.Tan(x)
	}
	s, c := sincos(x)
	return s.div(c).hi
}

// angleOf returns the angle of the vector (x, y), refining an estimate that is
// already good to a few units in the last place: rotating the vector back by
// the estimate leaves an angle so small that it equals its tangent.
func angleOf(y, x dd, estimate float64) float64 {
	s, c := sincos(estimate)
	num := y.mul(c).add(x.mul(s).neg())
	den := x.mul(c).add(y.mul(s))
	return dd{estimate, 0}.add(num.div(den)).hi
}

// Atan is Math.atan.
func Atan(x float64) float64 { return Atan2(x, 1) }

// Atan2 is Math.atan2.
func Atan2(y, x float64) float64 {
	estimate := math.Atan2(y, x)
	ax, ay := math.Abs(x), math.Abs(y)
	if ax == 0 || ay == 0 || !(ax < 0x1p500 && ay < 0x1p500) || math.Abs(estimate) < tiny {
		return estimate // exact, undefined, or beyond any coordinate
	}
	return angleOf(dd{y, 0}, dd{x, 0}, estimate)
}

// Asin is Math.asin.
func Asin(x float64) float64 {
	if x == 0 || !(math.Abs(x) < 1) || math.Abs(x) < tiny {
		return math.Asin(x)
	}
	cos := twoSum(1, -x).mul(twoSum(1, x)).sqrt()
	return angleOf(dd{x, 0}, cos, math.Asin(x))
}

// Acos is Math.acos.
func Acos(x float64) float64 {
	if !(math.Abs(x) < 1) {
		return math.Acos(x)
	}
	sin := twoSum(1, -x).mul(twoSum(1, x)).sqrt()
	return angleOf(sin, dd{x, 0}, math.Acos(x))
}
