package app

import (
	"bQuiz/internal/app/nav"
	"bQuiz/internal/app/screen/quiz"
	"bQuiz/internal/app/style"
	"bQuiz/internal/parser"

	tea "charm.land/bubbletea/v2"
)

type AppModel struct {
	active  nav.Route
	screens map[nav.Route]tea.Model

	completed bool

	windowSize style.BoxSize

	headerSize  style.BoxSize
	contentSize style.BoxSize
	footerSize  style.BoxSize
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

		windowSize: style.BoxSize{},

		headerSize:  style.BoxSize{H: 1},
		contentSize: style.BoxSize{},
		footerSize:  style.BoxSize{H: 1},
	}
}

// TODO: Remove this and do it the correct way
func (m AppModel) IsComplete() bool {
	return m.completed
}

func (m AppModel) Init() tea.Cmd {
	return m.screens[m.active].Init()
}
