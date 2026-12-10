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
		overlay("///// [b]Quiz (study thing)", h_float("v0.4 BETA ", gloss.Right, m.width)),
		gloss.Color(accent), gloss.Color("44"))

	m.progress.PercentageStyle = muted_s

	return gloss.JoinVertical(gloss.Left,
		m.progress.ViewAs(
			float64(len(m.questions)-len(m.pool))/float64(len(m.questions))),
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
		Padding(0, 1).
		Width(int(math.Floor(float64(m.width) * 0.75)))
	col2 = gloss.NewStyle().
		Padding(1, 1).
		Width(m.width - col1.GetWidth())

	for i, choice := range m.state.current.Choices {
		cursor, checked, style := "", " ", option_s

		if slices.Contains(m.selected, i) {
			checked = "X"
			style = optionChecked_s
		}

		if i == m.cursor {
			cursor = " "
			style = optionFocus_s
		}

		prefix := fmt.Sprintf("%s [%s] ", cursor, checked)
		line := gloss.NewStyle().
			Width(col1.GetWidth() - (len(prefix) + 5)). // L Padding (inner) + R Padding (inner) + L Padding (outer) + R Padding (outer) + Static Offset from Cursor
			Render(choice)

		bodyBuf.WriteString(style.Render(gloss.JoinHorizontal(gloss.Left,
			prefix, line)))

		bodyBuf.WriteByte('\n')
	}

	if (len(strings.Split(bodyBuf.String(), "\n")) + len(strings.Split(m.state.current.Prompt, "\n")) + 1) > 8 {
		col1 = col1.
			BorderRight(true).
			BorderStyle(gloss.NormalBorder()).
			BorderForeground(gloss.Color("238"))
		col2 = col2.Padding(0, 0).Width(m.width - col1.GetWidth() - 1)
	} else {
		col2 = col2.
			BorderLeft(true).
			BorderStyle(gloss.NormalBorder()).
			BorderForeground(gloss.Color("238"))
	}

	accuracyColor := gloss.Color("122")
	var accuracy float64 = 1
	if m.answered > 0 {
		accuracy = 1 - float64(m.missed)/float64(m.answered)
	}

	if accuracy < 0.6 {
		accuracyColor = gloss.Color("204")
	} else if accuracy < 0.8 {
		accuracyColor = gloss.Color("222")
	}

	return gloss.JoinVertical(gloss.Left,
		muted_s.Width(m.width).Render(fmt.Sprintf("Question %d", m.answered+1)),
		"",
		gloss.JoinHorizontal(gloss.Center,
			col1.Render(gloss.JoinVertical(gloss.Left,
				default_s.Render(fmt.Sprintf("%s", m.state.current.Prompt)),
				"",
				strings.TrimSuffix(bodyBuf.String(), "\n"))),
			col2.AlignHorizontal(gloss.Center).Render(gloss.JoinVertical(gloss.Center,
				muted_s.Render("Missed"),
				gloss.NewStyle().Foreground(gloss.Color("204")).Render(
					fmt.Sprintf("%d", m.missed)),
				"",
				muted_s.Render("Mastered"),
				default_s.Render(
					fmt.Sprintf("%d", len(m.questions)-len(m.pool))),
				"",
				muted_s.Render("Accuracy"),
				gloss.NewStyle().Foreground(accuracyColor).Render(
					fmt.Sprintf("%.2f%%", accuracy*100)),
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

	body := gloss.NewStyle().
		Padding(1, 0).
		Height(m.height - 8).
		AlignVertical(gloss.Center).
		Render(m.Body())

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
