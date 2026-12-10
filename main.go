package main

import (
	"bQuiz/internal/parser"
	"bQuiz/internal/tui"
	"fmt"
	"os"
	"path/filepath"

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
		p, err := os.Stat(arg)
		if err != nil {
			panic("Err: Invalid path supplied")
		}

		if p.IsDir() {
			dir, err := os.ReadDir(arg)
			if err != nil {
				panic("Err: Couldn't access contents of directory supplied (" + arg + ")")
			}

			for _, f := range dir {
				if f.IsDir() {
					continue
				}
				q, err := parser.LoadQuiz(filepath.Join(arg, f.Name()))
				if err != nil {
					continue
				}

				questions = append(questions, q...)
			}
		} else {
			q, err := parser.LoadQuiz(arg)
			if err != nil {
				panic(err.Error())
			}
			questions = append(questions, q...)
		}
	}

	p := tea.NewProgram(tui.InitialModel(questions))

	f, err := p.Run()

	if err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

	m, ok := f.(tui.Model)
	if !ok {
		panic("Err: If you're seeing this, something inexplicably catastrophic happened")
	}

	if len(m.GetPool()) == 0 {
		println("You've mastered everything! Nice work!")
	} else {
		println("(exited by user)")
	}

}
