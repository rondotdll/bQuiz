package tui

import gloss "charm.land/lipgloss/v2"

const accent = "#00ff55"

var (
	// Base Styles
	terminal_s = gloss.NewStyle().
			AlignHorizontal(gloss.Center).
			AlignVertical(gloss.Center)
	window_s = gloss.NewStyle().
			BorderStyle(gloss.RoundedBorder()).
			BorderForeground(gloss.Color("#235c36"))

	// General Styles
	default_s = gloss.NewStyle().
			Foreground(gloss.Color("252"))

	strong_s = gloss.NewStyle().
			Bold(true).
			Foreground(gloss.Color("248"))

	stronger_s = strong_s.Foreground(gloss.Color(accent))

	muted_s = gloss.NewStyle().
		Foreground(gloss.Color("240")).
		AlignHorizontal(gloss.Center)

	// Option Styles
	option_s = default_s.
			Foreground(gloss.Color("245")).
			Padding(0, 1)

	optionChecked_s = option_s.
			Foreground(gloss.White)

	optionFocus_s = option_s.
			Bold(true).
			Foreground(gloss.Color(accent))
)
