package main

import (
	"bQuiz/internal/parser"
	"bQuiz/internal/tui"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	args := os.Args[1:]

	var questions []parser.Question
	if len(args) == 0 {
		println("Usage: \n    bQuiz \"./QuizA.bqz\" \"./QuizB.bqz\" ...")
		os.Exit(1)
	}

	for _, arg := range args {
		questions = append(questions, parser.LoadQuiz(arg)...)
	}

	p := tea.NewProgram(tui.InitialModel(questions))

	f, err := p.Run()

	if err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

	m, ok := f.(tui.Model)
	if !ok {
		panic("Err: If you're seeing this, something inexplicably catastrophic happened.")
	}

	if len(m.GetPool()) == 0 {
		println("You've mastered everything! Nice work!")
	} else {
		println("(exited by user)")
	}

}
