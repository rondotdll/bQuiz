package tui

import (
	"bQuiz/internal/parser"
	"bQuiz/internal/tui/bubbles/progress"

	tea "charm.land/bubbletea/v2"
	gloss "charm.land/lipgloss/v2"
)

type Model struct {
	qid       int
	questions []parser.Question

	cursor   int
	selected []int
	progress progress.Model

	width  int
	height int
}

func InitialModel(questions []parser.Question) Model {
	return Model{
		qid:       0,
		questions: questions,
		selected:  []int{},
		progress: progress.New(
			progress.WithColors(gloss.Color(accent), gloss.Color("44")),
			progress.WithFillCharacters('/', '/')),
		width:  88,
		height: 24,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
