package app

import (
	. "bQuiz/internal/app/style"

	tea "charm.land/bubbletea/v2"
	gloss "charm.land/lipgloss/v2"
)

func (m AppModel) Header() string {
	var w = m.headerSize.W

	return GradientBackground(
		Overlay(CenterCenter, true,
			GradientForeground(FillRow("BUILT BY BORON / MADE BY HUMANS // ", w),
				0, gloss.Darken(gloss.Color(AccentColor), 0.1), gloss.Darken(gloss.Color(OffAccentColor), 0.1)),
			AppHeaderStyle.Render(" [ EXPERIMENTAL SOFTWARE ] "),
		), 0, gloss.Color(AccentColor), gloss.Color(OffAccentColor))
}

func (m AppModel) Footer() string {
	var w = m.footerSize.W

	return GradientBackground(
		Overlay(LeftCenter, false,
			Overlay(RightCenter, false,
				GradientForeground(FillRow("MADE BY HUMANS // BUILT BY BORON / ", w),
					0, gloss.Darken(gloss.Color(OffAccentColor), 0.1), gloss.Darken(gloss.Color(AccentColor), 0.1)),
				AppHeaderStyle.Render(" v0.5 BETA "),
			),
			AppHeaderStyle.Render(" [b]Quiz (study thing) "),
		), 0, gloss.Color(OffAccentColor), gloss.Color(AccentColor))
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
