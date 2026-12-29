package app

import (
	"bQuiz/internal/app/nav"
	"bQuiz/internal/app/screen/quiz"
	"bQuiz/internal/app/style"

	tea "charm.land/bubbletea/v2"
)

func (m AppModel) handleQuizMsg(isComplete bool) (tea.Model, tea.Cmd) {
	m.completed = isComplete
	return m, tea.Quit
}

func (m AppModel) handleNavMsg(route nav.Route) (tea.Model, tea.Cmd) {

	screen, exists := m.screens[route]

	if !exists || route == m.active {
		return m, nil
	}

	m.active = route

	updated, cmd := screen.Update(tea.WindowSizeMsg{
		Width:  m.contentSize.W,
		Height: m.contentSize.H,
	})

	m.screens[route] = updated

	return m, cmd
}

func (m AppModel) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	m.windowSize.W = msg.Width
	m.windowSize.H = msg.Height

	m.headerSize.W = m.windowSize.W

	m.contentSize.W = m.windowSize.W
	m.contentSize.H = m.windowSize.H - (m.headerSize.H + m.footerSize.H)

	m.footerSize.W = m.windowSize.W

	style.TerminalStyle = style.TerminalStyle.
		Width(m.contentSize.W).
		Height(m.contentSize.H)

	m.screens[m.active], cmd = m.screens[m.active].Update(
		tea.WindowSizeMsg{
			Width:  m.contentSize.W,
			Height: m.contentSize.H,
		})

	return m, cmd
}

func (m AppModel) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	m.screens[m.active], cmd = m.screens[m.active].Update(msg)

	if cmd != nil {
		goto end
	}

	switch msg.String() {
	case "ctrl+c", "q":

		return m, tea.Quit
	}

end:
	return m, nil
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd = nil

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

	return m, cmd
}
