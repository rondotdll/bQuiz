package app

import (
	"image/color"

	. "bQuiz/internal/app/style"

	tea "charm.land/bubbletea/v2"
	gloss "charm.land/lipgloss/v2"
)

func (m AppModel) Header() string {
	var w = m.headerSize.W

	return gloss.JoinVertical(gloss.Top,
		GradientBackground(Overlay(CenterCenter,
			GradientForeground(
				FillRow("MADE BY HUMANS BUILT BY BORON ", w),
				0, gloss.Darken(gloss.Color(AccentColor), 0.1), gloss.Darken(gloss.Color("44"), 0.1)),
			gloss.NewStyle().Foreground(color.Black).Render(" [ EXPERIMENTAL SOFTWARE ] "),
		), 0, gloss.Color(AccentColor), gloss.Color("44")),
		"",
		GradientForeground(
			Impose(
				" [b]Quiz (study thing)",
				FloatX("v0.5 BETA ", gloss.Right, w),
			), 0, gloss.Color(AccentColor), gloss.Color("44"),
		),
	)
}

func (m AppModel) Footer() string {
	return ""
}

func (m AppModel) View() tea.View {
	v := tea.NewView(
		gloss.JoinVertical(gloss.Top,
			m.Header(),
			TerminalStyle.
				Render(
					m.screens[m.active].View().Content,
				),
			m.Footer(),
		),
	)

	v.AltScreen = true

	return v
}
