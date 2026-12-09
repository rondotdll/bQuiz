package tui

import (
	"bQuiz/internal/parser"
	"bQuiz/internal/tui/bubbles/progress"

	tea "charm.land/bubbletea/v2"
	gloss "charm.land/lipgloss/v2"
)

type QuestionState struct {
	current, prev *parser.Question
}

type Model struct {
	pool  []Scored
	state QuestionState

	missed    int
	answered  int
	questions []parser.Question

	cursor   int
	selected []int
	progress progress.Model

	width  int
	height int
}

type Scored struct {
	question *parser.Question
	score    int
}

func InitialModel(questions []parser.Question) Model {
	var pool []Scored
	var state QuestionState

	if questions == nil || len(questions) < 1 {
		panic("Err: No questions provided")
	}

	for i := range questions {
		pool = append(pool, Scored{
			question: &questions[i],
			score:    0,
		})
	}

	state = QuestionState{
		current: pool[0].question,
		prev:    nil,
	}

	return Model{
		pool:  pool,
		state: state,

		missed:    0,
		answered:  0,
		questions: questions,

		cursor:   0,
		selected: []int{},
		progress: progress.New(
			progress.WithColors(gloss.Color(accent), gloss.Color("44")),
			progress.WithFillCharacters('/', '/')),

		width:  88,
		height: 24,
	}
}

func (m Model) GetPool() []Scored {
	return m.pool
}

func (m Model) Init() tea.Cmd {
	return nil
}
