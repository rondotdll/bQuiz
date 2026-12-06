package tui

import (
	"bQuiz/internal/tui/bubbles/progress"
	"slices"

	tea "charm.land/bubbletea/v2"
)

func (m Model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.question.Choices)-1 {
			m.cursor++
		}
	case "space":
		ok := slices.Contains(m.selected, m.cursor)
		isStrict, maxSelections := m.question.Strict, len(m.question.Answers)
		if isStrict {
			if len(m.selected) < maxSelections {
				goto toggle
			}
			if !ok {
				m.selected = removeAt(m.selected, 0)
			}
			goto toggle
		}
	toggle:
		if !ok {
			m.selected = append(m.selected, m.cursor)
		} else {
			m.selected = remove(m.selected, m.cursor)
		}
	case "enter":

	}

	return m, nil
}

func (m Model) handleWindowResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	terminal_s = terminal_s.Width(msg.Width).Height(msg.Height)
	m.progress.SetWidth(m.width - 1)
	return m, nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.handleWindowResize(msg)
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)
	case progress.FrameMsg:
		var cmd tea.Cmd
		m.progress, cmd = m.progress.Update(msg)
		return m, cmd
	}
	return m, nil
}
