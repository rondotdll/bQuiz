package quiz

import (
	"bQuiz/internal/parser"

	tea "charm.land/bubbletea/v2"
)

type QScored struct {
	question *parser.Question
	score    int
}

type QState struct {
	current, prev *parser.Question
}

type QuizModel struct {
	pool  []QScored
	state QState

	missed    int
	answered  int
	questions []parser.Question

	cursor   int
	selected []int

	width  int
	height int
}

func New(questions []parser.Question) *QuizModel {
	var pool []QScored
	var state QState

	if questions == nil || len(questions) < 1 {
		panic("Err: Quiz loaded with no questions")
	}

	for i := range questions {
		pool = append(pool, QScored{
			question: &questions[i],
			score:    0,
		})
	}

	state = QState{
		current: pool[0].question,
		prev:    nil,
	}

	return &QuizModel{
		pool:  pool,
		state: state,

		missed:    0,
		answered:  0,
		questions: questions,

		cursor:   0,
		selected: []int{},

		width:  88,
		height: 24,
	}
}

func (m QuizModel) Init() tea.Cmd {
	return nil
}
