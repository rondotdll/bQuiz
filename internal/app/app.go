package app

import (
	"bQuiz/internal/app/nav"
	"bQuiz/internal/app/screen/quiz"
	"bQuiz/internal/app/styles"
	"bQuiz/internal/parser"

	tea "charm.land/bubbletea/v2"
)

type AppModel struct {
	active  nav.Route
	screens map[nav.Route]tea.Model

	completed bool

	width  int
	height int
}

// TODO: Parser logic should be handled within the Menu screen
func New(questions []parser.Question) *AppModel {
	return &AppModel{
		active: nav.Quiz,
		screens: map[nav.Route]tea.Model{
			nav.Menu:     nil,
			nav.Quiz:     quiz.New(questions),
			nav.Feedback: nil,
		},

		completed: false,
	}
}

// TODO: Remove this and do it the correct way
func (m AppModel) IsComplete() bool {
	return m.completed
}

func (m AppModel) Init() tea.Cmd {
	return m.screens[m.active].Init()
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	m.screens[m.active], cmd = m.screens[m.active].Update(msg)

	if cmd != nil {
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.handleResize(msg)
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)
	case nav.NavMsg:
		return m.handleNavMsg(msg.Route)
	case quiz.QuizMsg:
		return m.handleQuizMsg(msg.IsComplete)
	}

	return m, nil
}

func (m AppModel) View() tea.View {
	v := tea.NewView(
		styles.TerminalStyle.
			Width(m.width).
			Height(m.height).
			Render(
				m.screens[m.active].View().Content,
			))

	v.AltScreen = true

	return v
}
