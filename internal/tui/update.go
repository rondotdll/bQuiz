package tui

import (
	"bQuiz/internal/tui/bubbles/progress"
	"math"
	"math/rand"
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
		if m.cursor < len(m.state.current.Choices)-1 {
			m.cursor++
		}
	case "space":
		ok := slices.Contains(m.selected, m.cursor)
		isStrict, maxSelections := m.state.current.Strict, len(m.state.current.Answers)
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
		if len(m.selected) < 1 {
			break
		}

		q, i := getScored(m.pool, m.state.current)
		if q == nil {
			panic("Err: If you're seeing this, something inexplicably catastrophic happened")
		}

		if m.ScoreQuestion() {
			q.score++

			if q.score >= 3 {
				m.pool = append(m.pool[:i], m.pool[i+1:]...)
				m.missed = int(math.Max(0, float64(m.missed-1)))
			}
		} else {
			q.score = 0
			m.missed++
		}

		m.selected = []int{}
		m.cursor = 0
		m.answered++

		m.state.prev = m.state.current

		// there's a very good chance this isn't any faster than a 3-part "if,else if" condition but idrc, lmao
		switch len(m.pool) {
		case 0:
			return m, tea.Quit
		case 1:
			m.state.current = m.pool[0].question
		default:
			for m.state.current == m.state.prev {
				m.state.current = m.pool[rand.Intn(len(m.pool))].question.ShuffleChoices()
			}
		}

	}

	return m, nil
}

func (m Model) handleWindowResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	terminal_s = terminal_s.Width(msg.Width).Height(msg.Height)
	m.progress.SetWidth(m.width - 1)
	return m, nil
}

func (m Model) ScoreQuestion() bool {
	q, c, i := m.state.current, 0, 0 // c = correct / i = incorrect

	for _, x := range m.selected {
		if slices.Contains(q.Answers, q.Choices[x]) {
			c++
		} else {
			i++
		}
	}
	if i == 0 && ((q.Strict && c == len(q.Answers)) || (!q.Strict && c > 0)) {
		return true
	}

	return false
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
