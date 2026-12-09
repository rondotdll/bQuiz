package parser

import (
	"errors"
	"os"
	"strings"
)

type ParseState int

const (
	Prompt ParseState = iota
	Choice
	Answer
)

func handle(e error) {
	if e != nil {
		panic(e)
	}
}

func FReadAllLines(path string) []string {
	buf, err := os.ReadFile(path)
	handle(err)

	return strings.Split(string(buf), "\n")
}

func LoadQuiz(path string) ([]Question, error) {
	var output []Question = []Question{Question{}}
	var parseState ParseState

	lines := FReadAllLines(path)

	if len(lines) < 1 {
		return []Question{}, errors.New("Err: Bad quiz file")
	}

	// TODO: Cleanup this logic
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) <= 0 {
			continue
		}

		q := &output[len(output)-1]

		switch line[0] {
		case '!':
			parseState = Prompt
			output = append(output, Question{})
			q = &output[len(output)-1]
			q.Strict = true
			q.Prompt += strings.Trim(strings.Replace(line, "!", "", 1), " ")
		case '?':
			parseState = Prompt
			output = append(output, Question{})
			q = &output[len(output)-1]
			q.Strict = false
			q.Prompt += strings.Trim(strings.Replace(line, "?", "", 1), " ")
		case '-':
			parseState = Choice
			q.Choices = append(q.Choices, strings.Trim(strings.Replace(line, "-", "", 1), " "))
		case 'X':
			parseState = Answer
			choice := strings.Trim(strings.Replace(line, "X", "", 1), " ")
			q.Choices = append(q.Choices, choice)
			q.Answers = append(q.Answers, choice)
		default:
			switch parseState {
			case Prompt:
				q.Prompt += "\n" + line
			case Choice:
				q.Choices[len(q.Choices)-1] += "\n" + line
			case Answer:
				q.Answers[len(q.Answers)-1] += "\n" + line
			}
		}

	}

	return output[1:], nil
}
