package main

import (
	"bQuiz/internal/parser"
	"bQuiz/internal/tui"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	test()

	questions := parser.LoadQuiz("./test_data/NetAuth_mod1.quiz")

	p := tea.NewProgram(tui.InitialModel(questions))

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}

func test() {

	//os.Exit(0)
}
