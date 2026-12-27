package quiz

import (
	. "bQuiz/internal/app/styles"
	"fmt"
	"math"
	"slices"
	"strings"

	progress "bQuiz/internal/app/bubbles/progress"

	tea "charm.land/bubbletea/v2"
	gloss "charm.land/lipgloss/v2"
)

func (m QuizModel) Header() string {
	title := GradientForeground(
		Overlay("///// [b]Quiz (study thing)", FloatX("v0.4 BETA ", gloss.Right, m.width)),
		gloss.Color(AccentColor), gloss.Color("44"))

	progressBar := progress.New(
		progress.WithColors(gloss.Color(AccentColor), gloss.Color("44")),
		progress.WithFillCharacters('/', '/'))
	progressBar.SetWidth(m.width - 1)
	progressBar.PercentageStyle = MutedStyle

	return gloss.JoinVertical(gloss.Left,
		progressBar.ViewAs(
			float64(len(m.questions)-len(m.pool))/float64(len(m.questions))),
		gloss.NewStyle().
			Width(m.width).
			BorderBottom(true).
			BorderStyle(gloss.NormalBorder()).
			BorderForeground(gloss.Color("238")).
			Render(title),
	)
}

func (m QuizModel) Body() string {
	var bodyBuf strings.Builder

	var col1 = gloss.NewStyle().
		Padding(0, 1).
		Width(int(math.Floor(float64(m.width) * 0.75)))

	var col2 = gloss.NewStyle().
		Padding(1, 1).
		Width(m.width - col1.GetWidth())

	for i, choice := range m.state.current.Choices {
		cursor, checked, style := "", " ", OptionStyle

		if slices.Contains(m.selected, i) {
			checked = "X"
			style = OptionCheckedStyle
		}

		if i == m.cursor {
			cursor = " "
			style = OptionFocusedStyle
		}

		prefix := fmt.Sprintf("%s [%s] ", cursor, checked)
		line := gloss.NewStyle().
			Width(col1.GetWidth() - (len(prefix) + 5)). // L Padding (inner) + R Padding (inner) + L Padding (outer) + R Padding (outer) + Static offset from Cursor
			Render(choice)

		bodyBuf.WriteString(style.Render(gloss.JoinHorizontal(
			gloss.Left, prefix, line,
		)))

		bodyBuf.WriteByte('\n')
	}

	if (len(strings.Split(bodyBuf.String(), "\n")) + len(strings.Split(m.state.current.Prompt, "\n")) + 1) > 8 {
		col1 = col1.
			BorderRight(true).
			BorderStyle(gloss.NormalBorder()).
			BorderForeground(gloss.Color("238"))
		col2 = col2.
			Padding(0, 0).
			Width(m.width - col1.GetWidth() - 1)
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
		MutedStyle.Width(m.width).Render(fmt.Sprintf("Question %d", m.answered+1)),
		"",
		gloss.JoinHorizontal(gloss.Center,
			col1.Render(gloss.JoinVertical(gloss.Left,
				DefaultStyle.Render(fmt.Sprintf("%s", m.state.current.Prompt)),
				"",
				strings.TrimSuffix(bodyBuf.String(), "\n")),
			),
			col2.AlignHorizontal(gloss.Center).Render(
				gloss.JoinVertical(gloss.Center,
					MutedStyle.Render("Missed"),
					gloss.NewStyle().Foreground(gloss.Color("204")).Render(
						fmt.Sprintf("%d", m.missed)),
					"",
					MutedStyle.Render("Mastered"),
					DefaultStyle.Render(
						fmt.Sprintf("%d", len(m.questions)-len(m.pool))),
					"",
					MutedStyle.Render("Accuracy"),
					gloss.NewStyle().Foreground(accuracyColor).Render(
						fmt.Sprintf("%0.2f%%", accuracy*100)),
				),
			),
		),
	)
}

func (m QuizModel) Footer() string {
	return MutedStyle.
		Width(m.width).
		Padding(1, 0).
		BorderTop(true).
		BorderStyle(gloss.NormalBorder()).
		BorderForeground(gloss.Color("238")).
		Render(
			StrongerStyle.Render("Space")+MutedStyle.Render(" to Select An Answer // ")+StrongerStyle.Render("Enter")+MutedStyle.Render(" to Submit An Answer")+"\n",
			MutedStyle.Render("[ ")+StrongStyle.Render("Q")+MutedStyle.Render(" or ")+StrongStyle.Render("^C")+MutedStyle.Render(" to Exit ]"),
		)
}

func (m QuizModel) View() tea.View {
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

	return tea.NewView(content)
}
