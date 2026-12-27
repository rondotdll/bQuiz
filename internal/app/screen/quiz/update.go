package quiz

import (
	"math"
	"math/rand"
	"slices"

	tea "charm.land/bubbletea/v2"
)

func (m QuizModel) handleResize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {

	m.headerSize = BoxSize{
		w: msg.Width,
		h: headerHeightTarget,
	}

	m.bodySize = BoxSize{
		w: int(math.Floor(math.Min(
			float64(msg.Width)*0.8,
			bodyWidthTarget))),
		h: int(math.Floor(math.Min(
			float64(msg.Height)*0.8,
			bodyHeightTarget))),
	}

	m.footerSize = BoxSize{
		w: int(math.Floor(math.Min(
			float64(msg.Width),
			footerWidthTarget))),
		h: footerHeightTarget,
	}

	return m, nil
}

func (m QuizModel) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "w", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "s", "j":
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

		if m.scoreQuestion() {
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

		// there's a very good chance this isn't any faster than a 3-clause "if,else if" condition but idrc, lmao
		switch len(m.pool) {
		case 0:
			return m, func() tea.Msg { return QuizMsg{true} }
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

func (m QuizModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.handleResize(msg)
	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)
	default:
		return m, nil
	}
}
