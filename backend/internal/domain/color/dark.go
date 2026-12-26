package color

import (
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/geom"
	"github.com/vinaycharlie01/xdraw/backend/internal/domain/jsnum"
)

// hueRotation is CSS hue-rotate(180deg), rounded at each step as float64.
var hueRotation = func() [9]float64 {
	angle := geom.DegreesToRadians(180)
	c, s := jsnum.Cos(angle), jsnum.Sin(angle)
	row := func(base, cos, sin float64) float64 {
		return base + float64(c*cos) + float64(s*sin)
	}
	return [9]float64{
		row(0.213, 0.787, -0.213), row(0.715, -0.715, -0.715), row(0.072, -0.072, 0.928),
		row(0.213, -0.213, 0.143), row(0.715, 0.285, 0.14), row(0.072, -0.072, -0.283),
		row(0.213, -0.213, -0.787), row(0.715, -0.715, 0.715), row(0.072, 0.928, 0.072),
	}
}()

func rotateHue(rgb [3]float64) [3]float64 {
	r, g, b := rgb[0]/255, rgb[1]/255, rgb[2]/255
	var out [3]float64
	for i := range out {
		m := hueRotation[i*3 : i*3+3]
		out[i] = jsnum.Round(geom.Clamp(float64(r*m[0])+float64(g*m[1])+float64(b*m[2]), 0, 1) * 255)
	}
	return out
}

// invert is how far dark mode inverts, as in CSS invert(93%).
var invert = func() float64 { percent := 93.0; return percent / 100 }()

func (c Color) mapped(fn func([3]float64) [3]float64) string {
	v := fn([3]float64{jsnum.Round(c.R), jsnum.Round(c.G), jsnum.Round(c.B)})
	return hexOf(v[0], v[1], v[2], c.A)
}

// Dark returns the color as dark mode shows it, the same as the CSS filter
// invert(93%) hue-rotate(180deg).
func Dark(s string) string {
	return Parse(s).mapped(func(v [3]float64) [3]float64 {
		for i := range v {
			v[i] = jsnum.Round(geom.Clamp(float64(v[i]*(1-invert))+float64((255-v[i])*invert), 0, 255))
		}
		return rotateHue(v)
	})
}

// Undark reverses Dark as far as rounding allows.
func Undark(s string) string {
	return Parse(s).mapped(func(v [3]float64) [3]float64 {
		v = rotateHue(v)
		for i := range v {
			v[i] = jsnum.Round(geom.Clamp((v[i]-float64(255*invert))/(1-2*invert), 0, 255))
		}
		return v
	})
}

// Themed applies Dark in dark mode.
func Themed(s string, dark bool) string {
	if dark {
		return Dark(s)
	}
	return s
}
