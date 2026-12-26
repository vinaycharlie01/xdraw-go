package laser_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/laser"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		in := paritytest.Arg[struct {
			Size, Streamline, Simplify *float64
			KeepHead                   bool
			SimplifyPhase              string
		}](t, c, 1)
		o := laser.DefaultOptions()
		o.KeepHead = in.KeepHead
		for _, f := range []struct{ to, from *float64 }{
			{&o.Size, in.Size}, {&o.Streamline, in.Streamline}, {&o.Simplify, in.Simplify},
		} {
			if f.from != nil {
				*f.to = *f.from
			}
		}
		if in.SimplifyPhase == "input" {
			o.Phase = laser.SimplifyInput
		}
		if c.Fn == "tapered" {
			o.SizeMapping = func(d laser.SizeDetails) float64 {
				if d.Index < 2 {
					return 0
				}
				return d.Pressure
			}
		}
		l := laser.New(o)
		for _, p := range paritytest.Arg[[]laser.Point](t, c, 0) {
			l.Add(p)
		}
		return l.Outline()
	})
}
