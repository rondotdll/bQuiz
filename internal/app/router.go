package app

import (
	"bQuiz/internal/app/nav"
	"bQuiz/internal/app/styles"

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
		Width:  m.width,
		Height: m.height,
	})

	m.screens[route] = updated

	return m, cmd
}

func (m AppModel) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	styles.TerminalStyle = styles.TerminalStyle.Width(msg.Width).Height(msg.Height)
	return m, nil
}

func (m AppModel) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":

		return m, tea.Quit
	}
	return m, nil
}
