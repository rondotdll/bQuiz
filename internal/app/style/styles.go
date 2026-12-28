package style

import (
	. "charm.land/lipgloss/v2"
)

const AccentColor = "#00ff55"

var (
	// Base Styles
	TerminalStyle = NewStyle().
			Padding(0).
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
