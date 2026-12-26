package fracindex_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/fracindex"
	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		a, b := paritytest.Arg[string](t, c, 0), paritytest.Arg[string](t, c, 1)
		var out any
		var err error
		if c.Fn == "nBetween" {
			out, err = fracindex.NBetween(a, b, paritytest.Arg[int](t, c, 2))
		} else {
			out, err = fracindex.Between(a, b)
		}
		if err != nil {
			return "error"
		}
		return out
	})
}
