package quiz

import (
	"bQuiz/internal/parser"

	. "bQuiz/internal/app/style"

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

	//width  int
	//height int

	headerSize BoxSize
	bodySize   BoxSize
	footerSize BoxSize
}

const (
	headerWidthTarget  = 255
	headerHeightTarget = 1

	bodyWidthTarget  = 80
	bodyHeightTarget = 28

	footerWidthTarget  = 88
	footerHeightTarget = 4

	progressHeaderEmptyChar  = '▔'
	progressHeaderFilledChar = '▀'
)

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

		headerSize: BoxSize{
			W: headerWidthTarget,
			H: headerHeightTarget,
		},
		bodySize: BoxSize{
			W: bodyWidthTarget,
			H: bodyHeightTarget,
		},
		footerSize: BoxSize{
			W: footerWidthTarget,
			H: footerHeightTarget,
		},
	}
}

func (m QuizModel) Init() tea.Cmd {
	return nil
}
