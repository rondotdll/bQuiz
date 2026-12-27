package styles

import (
	"image/color"
	"strings"

	. "charm.land/lipgloss/v2"
)

const AccentColor = "#00ff55"

var (
	// Base Styles
	TerminalStyle = NewStyle().
			AlignHorizontal(Center).
			AlignVertical(Center)

	WindowStyle = NewStyle()
	//BorderStyle(RoundedBorder()).
	//BorderForeground(Color("#235c36"))

	// General Styles
	DefaultStyle = NewStyle().
			Foreground(Color("252"))

	StrongStyle = NewStyle().
			Bold(true).
			Foreground(Color("248"))

	StrongerStyle = StrongStyle.Foreground(Color(AccentColor))

	MutedStyle = NewStyle().
			Foreground(Color("240")).
			AlignHorizontal(Center)

	// Option Styles
	OptionStyle = DefaultStyle.
			Foreground(Color("245")).
			Padding(0, 1)

	OptionCheckedStyle = OptionStyle.
				Foreground(White)

	OptionFocusedStyle = OptionStyle.
				Bold(true).
				Foreground(Color(AccentColor))
)

// Impose
// superimposes string b over string a, ignoring whitespace.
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

func FillX(s string, w int) string {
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
