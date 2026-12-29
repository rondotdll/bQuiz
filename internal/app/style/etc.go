package style

// file is cursed af ngl (sorry lol)
// #MadeByHumans

import (
	"image/color"
	"math"
	"strings"

	. "charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Overlay
// overlays a string [b] on top of another string [a] using some align value [align]
//
// For Example:
//
// println(Overlay(gloss.Center, "IOHSMSRNIGLOMDRNIHAFMIAFMFR", " (reference) ")) -> "IOHSMDR (reference) MIAFMFR"
//
// Setting `trim` to true will ignore whitespace
func Overlay(align Alignment, trim bool, a, b string) string {
	aw, ah := Size(a)
	bw, bh := Size(b)

	/* Why ScreenBuffers instead of Canvases you might ask?
	 * See comment in GradientForeground() */
	buf := uv.NewScreenBuffer(max(aw, bw), max(ah, bh))
	buf.Clear()

	la := NewLayer(a).Z(0)
	lb := NewLayer(b).Z(1)

	// brace yourself, next 24 lines are wack asf
	/* (compiler wanted to complain about duplicated code fragments) */
	h, v := func(foo *Layer, bar *Layer) (*Layer, *Layer) {
		x := foo
		y := foo

		if foo.Width() > bar.Width() {
			x = bar
		}
		if foo.Height() > bar.Height() {
			y = bar
		}

		return x, y
	}(la, lb)

	h.X(int(
		(math.Max(float64(la.Width()), float64(lb.Width())) * float64(align.X)) -
			(math.Min(float64(la.Width()), float64(lb.Width())) * float64(align.X)),
	))

	v.Y(int(
		(math.Max(float64(la.Height()), float64(lb.Height())) * float64(align.Y)) -
			(math.Min(float64(la.Height()), float64(lb.Height())) * float64(align.Y)),
	))

	c := NewCompositor(la, lb)
	c.Draw(buf, buf.Bounds())

	if trim {
		return strings.TrimSpace(buf.Render())
	}

	return buf.Render()
}

// Impose
// superimposes a string [b] over another string [a], ignoring whitespace.
//
// For Example:
//
// println(Impose("aardvark", "   BAT")) -> "aarBATrk"`
//
// Setting `trim` to true will ignore whitespace
func Impose(trim bool, a, b string) string {
	aw, ah := Size(a)
	bw, bh := Size(b)

	/* Why ScreenBuffers instead of Canvases you might ask?
	 * See comment in GradientForeground() */

	// base layer
	base := uv.NewScreenBuffer(max(aw, bw), max(ah, bh))
	base.Clear()
	NewLayer(a).Draw(base, base.Bounds())

	// top layer
	top := uv.NewScreenBuffer(bw, bh)
	top.Clear()
	NewLayer(b).Draw(top, top.Bounds())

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

	out := base.Render()
	if trim {
		out = strings.TrimSpace(out)
	}

	return out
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

	/* Fun Fact: Canvas.Render() automatically trims any trailing whitespace!
	 * This means that gradients will NOT apply to any right-padded strings. */
	//v := NewCanvas(w, h)
	//v.Compose(NewLayer(s))
	buf := uv.NewScreenBuffer(w, h)
	buf.Method = ansi.GraphemeWidth

	NewLayer(s).Draw(buf, buf.Bounds())

	for y := range h {
		for x := range w {
			// cell (perfect)
			if c := buf.CellAt(x, y); c != nil {
				c.Style.Fg = g[y*w+x]
			}
		}
	}

	//return v.Render() // <- Why is there not a flag to ignore or include whitespace???
	return buf.Render()
}

// GradientBackground
// Applies a foreground gradient to a string.
func GradientBackground(s string, angle float64, stops ...color.Color) string {
	// width, height
	w, h := Size(s)

	// gradient (blend)
	g := Blend2D(w, h, angle, stops...)

	buf := uv.NewScreenBuffer(w, h)
	buf.Method = ansi.GraphemeWidth
	buf.Clear()

	NewLayer(s).Draw(buf, buf.Bounds())

	for y := range h {
		for x := range w {
			// cell (perfect)
			c := buf.CellAt(x, y)

			/* nil cells imply whitespace; since we're applying background colors
			 * we need to populate said whitespace with empty cells to be styled. */
			if c == nil { // impossible edge case? (should handle anyways)
				c = new(uv.Cell)
				c.Empty()

				buf.SetCell(x, y, c)
			}

			c.Style.Bg = g[y*w+x]
		}
	}

	return buf.Render()
}
