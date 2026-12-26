package link

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/paritytest"
)

func TestParity(t *testing.T) {
	paritytest.Run(t, nil, func(t testing.TB, c paritytest.Case) any {
		return Normalize(paritytest.Arg[string](t, c, 0))
	})
}
