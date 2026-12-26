package paritytest

import (
	"strings"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/font"
)

// Ruler measures text the way it was when the results were recorded.
type Ruler struct{}

// LineWidth returns the made-up width of a line.
func (Ruler) LineWidth(line string, f font.Font) float64 {
	units, step, kern := 0.0, 20.0, 0.1
	for _, r := range line {
		switch {
		case r > 0x2e80:
			units++
		case r == ' ':
			units += 0.25
		default:
			units += 0.5 + float64(r%7)/step
		}
	}
	units -= float64(float64(strings.Count(line, "AV")) * kern)
	return units * f.Size
}
