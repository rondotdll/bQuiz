package style

import (
	"image/color"
	"strings"

	. "charm.land/lipgloss/v2"
)

// Overlay
// overlays a string [b] on top of another string [a] using some align value [pos]
//
// For Example:
//
// println(Overlay(gloss.Center, "IOHSMDRNIGLOMDRNIHAFMIAFMFR", " (reference) ")) -> "IOHSMDR (reference) MIAFMFR"
func Overlay(align Alignment, a, b string) string {
	aw, ah := Size(a)
	bw, bh := Size(b)

	base := NewCanvas(
		max(aw, bw),
		max(ah, bh),
	)

	la := NewLayer(a).Z(0)
	lb := NewLayer(b).Z(1)

	if aw > bw {
		lb.X(int(float64(aw)*float64(align.X)) - int(float64(bw)*float64(align.X)))
	} else if aw < bw {
		la.X(int(float64(bw)*float64(align.X)) - int(float64(aw)*float64(align.X)))
	}

	if ah > bh {
		lb.Y(int(float64(ah)*float64(align.Y)) - int(float64(bh)*float64(align.Y)))
	} else if ah < bh {
		la.Y(int(float64(bh)*float64(align.Y)) - int(float64(ah)*float64(align.Y)))
	}

	return base.Compose(NewCompositor(la, lb)).Render()
}

// Impose
// superimposes a string [b] over another string [a], ignoring whitespace.
//
// For Example:
//
// println(Impose("aardvark", "   BAT")) -> "aarBATrk"`
func Impose(a, b string) string {
	aw, ah := Size(a)
	bw, bh := Size(b)

	base := NewCanvas(
		max(aw, bw),
		max(ah, bh),
	).Compose(NewLayer(a))

	top := NewCanvas(
		bw,
		bh,
	).Compose(NewLayer(b))

	for y := range bh {
		for x := range bw {
			// cell
			c := top.CellAt(x, y)
			if c == nil ||
				c.Width == 0 ||
				c.Content == " " ||
				c.Content == "" {
				continue
			}

			base.SetCell(x, y, c)
		}
	}

	return base.Render()
}

// FillRow
// Fills the entire width [w] of a row by duplicating a string [s]
func FillRow(s string, w int) string {
	var result strings.Builder
	// cell
	c := []rune(s)

	result.Grow(w)

	for i := range w {
		result.WriteRune(c[i%len(c)])
	}

	return result.String()
}

// FloatX
// Floats a string [s] to the specified position [pos] within the width [w].
func FloatX(s string, pos Position, w int) string {
	return NewStyle().Width(w).AlignHorizontal(pos).Render(s)
}

// GradientForeground
// Applies a foreground gradient to a string.
func GradientForeground(s string, angle float64, stops ...color.Color) string {
	// width, height
	w, h := Size(s)

	// gradient (blend)
	g := Blend2D(w, h, angle, stops...)

	// view (canvas)
	v := NewCanvas(w, h)
	v.Compose(NewLayer(s))

	for y := range h {
		for x := range w {
			// cell
			if c := v.CellAt(x, y); c != nil {
				c.Style.Fg = g[y*w+x]
			}
		}
	}

	return v.Render()
}

// GradientBackground
// Applies a foreground gradient to a string.
func GradientBackground(s string, angle float64, stops ...color.Color) string {
	// width, height
	w, h := Size(s)

	// gradient (blend)
	g := Blend2D(w, h, angle, stops...)

	// view (canvas)
	v := NewCanvas(w, h)
	v.Compose(NewLayer(s))

	for y := range h {
		for x := range w {
			// cell
			if c := v.CellAt(x, y); c != nil {
				c.Style.Bg = g[y*w+x]
			}
		}
	}

	return v.Render()
}
