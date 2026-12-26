package jsnum

// Random is the seeded generator behind every hand-drawn shape: a
// Lehmer/Park-Miller sequence truncated to 31 bits.
type Random struct {
	seed     int32
	fallback func() float64
}

// NewRandom returns a generator for the seed. A generator whose seed is or
// becomes 0 draws from fallback instead, which stands in for Math.random.
func NewRandom(seed int32, fallback func() float64) *Random {
	return &Random{seed: seed, fallback: fallback}
}

// Next returns the next number in [0, 1).
func (r *Random) Next() float64 {
	if r.seed == 0 {
		return r.fallback()
	}
	r.seed = Imul(48271, r.seed)
	return float64(r.seed&0x7fffffff) / (1 << 31)
}
