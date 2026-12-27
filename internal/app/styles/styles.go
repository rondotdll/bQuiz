package styles

import (
	"image/color"
	"strings"

	gloss "charm.land/lipgloss/v2"
)

const AccentColor = "#00ff55"

var (
	// Base Styles
	TerminalStyle = gloss.NewStyle().
			AlignHorizontal(gloss.Center).
			AlignVertical(gloss.Center)

	WindowStyle = gloss.NewStyle().
			BorderStyle(gloss.RoundedBorder()).
			BorderForeground(gloss.Color("#235c36"))

	// General Styles
	DefaultStyle = gloss.NewStyle().
			Foreground(gloss.Color("252"))

	StrongStyle = gloss.NewStyle().
			Bold(true).
			Foreground(gloss.Color("248"))

	StrongerStyle = StrongStyle.Foreground(gloss.Color(AccentColor))

	MutedStyle = gloss.NewStyle().
			Foreground(gloss.Color("240")).
			AlignHorizontal(gloss.Center)

	// Option Styles
	OptionStyle = DefaultStyle.
			Foreground(gloss.Color("245")).
			Padding(0, 1)

	OptionCheckedStyle = OptionStyle.
				Foreground(gloss.White)

	OptionFocusedStyle = OptionStyle.
				Bold(true).
				Foreground(gloss.Color(AccentColor))
)

// Overlay
// superimposes string b over string a, ignoring whitespace.
//
// For Example:
//
// println(Overlay("aardvark", "   BAT")) -> "aarBATrk"`
func Overlay(a, b string) string {
	result := []rune(a)

	for i, c := range []rune(b) {
		if i >= len(result) {
			result = append(result, c)
		} else if c != ' ' {
			result[i] = c
		}
	}

	return string(result)
}

// Floats a string [s] to the specified position [pos] within the width [w].
func FloatX(s string, pos gloss.Position, w int) string {
	return gloss.NewStyle().Width(w).AlignHorizontal(pos).Render(s)
}

// Applies a foreground gradient to a string.
func GradientForeground(s string, stops ...color.Color) string {
	r := []rune(s)
	gradient := gloss.Blend1D(len(r), stops...)

	var result strings.Builder

	for i, c := range r {
		result.WriteString(
			gloss.NewStyle().
				Foreground(gradient[i]).
				Render(string(c)))
	}

	return result.String()
}
