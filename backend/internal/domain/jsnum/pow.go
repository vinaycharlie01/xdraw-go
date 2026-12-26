package jsnum

import "math"

var ln2 = dd{6.931471805599452862e-01, 2.319046813846299558e-17}

// exp returns e**x for |x| < 700.
func (x dd) exp() dd {
	k := math.RoundToEven(x.hi / ln2.hi)
	r := x.add(ln2.mul(dd{k, 0}).neg())
	// Terms up to r^22/22! with |r| <= ln2/2 leave an error under 2^-100.
	p := invFact[20]
	for i := 21; i >= 2; i-- {
		p = invFact[i-2].add(r.mul(p))
	}
	p = dd{1, 0}.add(r.add(r.mul(r).mul(p)))
	return dd{math.Ldexp(p.hi, int(k)), math.Ldexp(p.lo, int(k))}
}

// log returns ln(x), improving the library's estimate by one Newton step.
func log(x float64) dd {
	l := math.Log(x)
	e := dd{x, 0}.mul(dd{-l, 0}.exp()).add(dd{-1, 0})
	// ln(1+e) = e - e²/2 with |e| around 2^-50.
	return dd{l, 0}.add(e.add(dd{-e.hi * e.hi / 2, 0}))
}

// Pow is Math.pow, and the ** operator.
func Pow(x, y float64) float64 {
	switch {
	case y == 2:
		return x * x
	case y != 0 && math.IsNaN(y), math.Abs(x) == 1 && math.IsInf(y, 0):
		return math.NaN() // where JavaScript departs from IEEE 754
	}
	estimate := math.Pow(x, y)
	a := math.Abs(estimate)
	if x == 0 || y == 0 || !(a > 0x1p-900 && a < 0x1p900) || !(math.Abs(x) < 0x1p900) || math.Abs(x) < 0x1p-900 {
		return estimate
	}
	if n := math.Abs(y); n == math.Trunc(n) && n <= 64 {
		p, sq := dd{1, 0}, dd{x, 0}
		for k := int(n); ; {
			if k&1 == 1 {
				p = p.mul(sq)
			}
			if k >>= 1; k == 0 {
				break
			}
			sq = sq.mul(sq)
		}
		if y < 0 {
			p = dd{1, 0}.div(p)
		}
		return p.hi
	}
	return math.Copysign(log(math.Abs(x)).mul(dd{y, 0}).exp().hi, estimate)
}

// Hypot is Math.hypot. V8 scales by the largest magnitude and sums the squares
// with Kahan compensation; the result is not always the nearest float64.
func Hypot(values ...float64) float64 {
	largest, nan := 0.0, false
	for _, v := range values {
		if math.IsInf(v, 0) {
			return math.Inf(1)
		}
		nan = nan || math.IsNaN(v)
		largest = max(largest, math.Abs(v))
	}
	if nan {
		return math.NaN()
	}
	if largest == 0 {
		return 0
	}
	sum, comp := 0.0, 0.0
	for _, v := range values {
		n := v / largest
		// The conversion keeps arm64 from fusing the product.
		term := float64(n*n) - comp
		next := sum + term
		comp = (next - sum) - term
		sum = next
	}
	return math.Sqrt(sum) * largest
}
