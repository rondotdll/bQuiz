package tui

import (
	"fmt"
	"math"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	gloss "charm.land/lipgloss/v2"
)

func (m Model) Header() string {
	title := GradientForeground(
		overlay("///// [b]Quiz (study thing)", h_float("v0.1 BETA ", gloss.Right, m.width)),
		gloss.Color(accent), gloss.Color("44"))

	m.progress.PercentageStyle = muted_s

	return gloss.JoinVertical(gloss.Left,
		m.progress.ViewAs(0.5),
		gloss.NewStyle().
			Width(m.width).
			BorderBottom(true).
			BorderStyle(gloss.NormalBorder()).
			BorderForeground(gloss.Color("238")).Render(title),
	)
}

func (m Model) Body() string {
	var bodyBuf strings.Builder
	var col1, col2 gloss.Style
	col1 = gloss.NewStyle().
		Padding(1, 1).
		Width(int(math.Floor(float64(m.width) * 0.66))).
		BorderRight(true).
		BorderStyle(gloss.NormalBorder()).
		BorderForeground(gloss.Color("238"))
	col2 = gloss.NewStyle().
		Padding(1, 1).
		Width(m.width - col1.GetWidth())

	for i, choice := range m.question.Choices {
		cursor := ""
		checked := " "
		style := option_s

		if slices.Contains(m.selected, i) {
			checked = "X"
			style = optionChecked_s
		}

		if i == m.cursor {
			cursor = " "
			style = optionFocus_s
		}

		if strings.Contains(choice, "\n") {
			choice = fmt.Sprintf(strings.Join(strings.Split(choice, "\n"), "\n     %s"), cursor)
		}

		bodyBuf.WriteString(style.Render(
			fmt.Sprintf("%s [%s] %s", cursor, checked, choice)))

		bodyBuf.WriteByte('\n')
	}

	return gloss.JoinVertical(gloss.Left,
		muted_s.Width(m.width).Render(fmt.Sprintf("Question %d", m.qid)),
		"",
		gloss.JoinHorizontal(gloss.Center,
			col1.Padding(0, 1).Render(gloss.JoinVertical(gloss.Left,
				default_s.Render(fmt.Sprintf("%s", m.question.Prompt)),
				"",
				strings.TrimSuffix(bodyBuf.String(), "\n"))),
			col2.Render(gloss.JoinVertical(gloss.Left,
				"Poop",
				"God",
			)),
		),
	)
}

func (m Model) Footer() string {
	return muted_s.
		Width(m.width).
		Padding(1, 0).
		BorderTop(true).
		BorderStyle(gloss.NormalBorder()).
		BorderForeground(gloss.Color("238")).
		Render(
			stronger_s.Render("Space")+muted_s.Render(" to Select an answer // ")+stronger_s.Render("Enter")+muted_s.Render(" to Submit an answer")+"\n",
			muted_s.Render("[ ")+strong_s.Render("Q")+muted_s.Render(" or ")+strong_s.Render("^C")+muted_s.Render(" to Exit")+muted_s.Render(" ]"),
		)
}

func (m Model) View() tea.View {

	header := m.Header()
	footer := m.Footer()

	body := gloss.NewStyle().Padding(1, 0).Render(m.Body())

	content := gloss.JoinVertical(gloss.Left,
		header,
		body,
		footer,
	)

	r := tea.NewView(
		terminal_s.Render(window_s.Render(content)),
	)

	r.AltScreen = true
	return r
}
