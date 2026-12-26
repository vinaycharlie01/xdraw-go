package export

import (
	"math"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/element"
)

// Fit is how content that doesn't have the asked size is treated.
type Fit int

// Fits.
const (
	// FitAuto is FitContain when a size but no place is given, else FitNone.
	FitAuto Fit = iota
	// FitNone cuts off or leaves room.
	FitNone
	// FitContain scales the content to the size.
	FitContain
)

// Size decides the size of the image and which part of the drawing it shows.
// The zero value shows everything, at its own size, with the default padding.
type Size struct {
	// Padding is the room around the drawing; nil means DefaultPadding.
	Padding *float64
	// Scale enlarges the result; 0 means 1.
	Scale float64
	// Side is the length of the longer side, padding included; 0 for any.
	Side float64
	// MaxSide shrinks a drawing whose longer side is above it; 0 for any.
	MaxSide float64
	// Width and Height are the size of the image; nil for the drawing's.
	Width, Height *float64
	// X and Y are the top left corner in the drawing; nil for a centered
	// drawing.
	X, Y *float64
	// FromContent measures X and Y from the corner of what is drawn.
	FromContent bool
	Fit         Fit
	// TopLeft puts the drawing in the top left corner instead of the center.
	TopLeft bool
}

const (
	// DefaultPadding is the room around a drawing.
	DefaultPadding = 10
	// smallest is how much of a target size is kept from the padding.
	smallest = 20
)

// view is the part of the drawing to show, and the size to show it at.
type view struct {
	x, y          float64
	width, height float64
	scale         float64
	padding       float64 // in the drawing's own size
}

func (s Size) padding() float64 {
	if s.Padding == nil {
		return DefaultPadding
	}
	return *s.Padding
}

func clampPadding(padding float64, targets ...float64) float64 {
	for _, t := range targets {
		padding = min(padding, (t-smallest)/2)
	}
	return max(0, padding)
}

// view fits the bounds of what is drawn.
func (s Size) view(content element.Bounds) view {
	side, maxSide := max(s.Side, 0), max(s.MaxSide, 0)
	if side > 0 {
		maxSide = 0
	}
	fit := s.Fit
	if fit == FitAuto {
		fit = FitNone
		if s.X == nil && s.Y == nil && (s.Width != nil || s.Height != nil || side > 0 || maxSide > 0) {
			fit = FitContain
		}
	}
	fixedX, fixedY := s.X, s.Y
	if fit == FitContain || side > 0 || maxSide > 0 {
		fixedX, fixedY = nil, nil
	}

	contentWidth, contentHeight := math.Abs(content[0]-content[2]), math.Abs(content[1]-content[3])
	width, height := contentWidth, contentHeight
	var given []float64
	if s.Width != nil {
		width = *s.Width
		given = append(given, width)
	}
	if s.Height != nil {
		height = *s.Height
		given = append(given, height)
	}
	if len(given) == 0 {
		given = []float64{width, height}
	}

	padding := s.padding()
	switch {
	case side > 0:
		padding = clampPadding(padding, side)
	case maxSide > 0:
		padding = clampPadding(padding, maxSide)
	case fit == FitContain:
		padding = clampPadding(padding, given...)
	}
	if fit == FitContain {
		if s.Width != nil && s.Height == nil && contentWidth > 0 {
			height = float64((*s.Width-padding*2)*contentHeight)/contentWidth + padding*2
		} else if s.Height != nil && s.Width == nil && contentHeight > 0 {
			width = float64((*s.Height-padding*2)*contentWidth)/contentHeight + padding*2
		}
	}

	scale := 1.0
	switch {
	case side > 0 || maxSide > 0:
		longer := max(width, height)
		if side > 0 {
			scale = (side - padding*2) / longer
		} else if limit := maxSide - padding*2; limit < longer {
			scale = limit / longer
		}
		width *= scale
		height *= scale
	case fit == FitContain:
		width -= padding * 2
		height -= padding * 2
		scale = math.Inf(1)
		if contentWidth > 0 {
			scale = min(scale, width/contentWidth)
		}
		if contentHeight > 0 {
			scale = min(scale, height/contentHeight)
		}
		if math.IsInf(scale, 0) || math.IsNaN(scale) {
			scale = 1
		}
	}

	place := func(fixed *float64, start, size, contentSize float64) float64 {
		switch {
		case fixed != nil && s.FromContent:
			return *fixed + start
		case fixed != nil:
			return *fixed
		case s.TopLeft:
			return start
		}
		return start - (size/scale/2 - contentSize/2)
	}
	v := view{
		x:       place(fixedX, content[0], width, contentWidth),
		y:       place(fixedY, content[1], height, contentHeight),
		padding: padding / scale,
	}
	enlarge := s.Scale
	if enlarge == 0 {
		enlarge = 1
	}
	v.scale = scale * enlarge
	v.width = width*enlarge + float64(padding*2*enlarge)
	v.height = height*enlarge + float64(padding*2*enlarge)
	return v
}
