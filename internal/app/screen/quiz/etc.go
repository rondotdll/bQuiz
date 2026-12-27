package quiz

import (
	"bQuiz/internal/parser"
	"slices"
)

// Scores the question for correctness; true if correct, false if incorrect
func (m QuizModel) scoreQuestion() bool {
	q, c, i := m.state.current, 0, 0 // c = correct / i = incorrect

	for _, x := range m.selected {
		if slices.Contains(q.Answers, q.Choices[x]) {
			c++
		} else {
			i++
		}
	}
	if i == 0 && ((q.Strict && c == len(q.Answers)) || (!q.Strict && c > 0)) {
		return true
	}

	return false
}

// Gets pointer to and the index of q in s.
// Returns (nil, -1) if q isn't found
func getScored(s []QScored, q *parser.Question) (*QScored, int) {
	for i, v := range s {
		if v.question == q {
			return &(s[i]), i
		}
	}
	return nil, -1
}

// Remove an item v from a slice
func remove(slice []int, v int) []int {
	s := slices.Index(slice, v)
	if s == -1 {
		return slice
	}
	return append(slice[:s], slice[s+1:]...)
}

// Remove an item from a slice at a index i
func removeAt(slice []int, i int) []int {
	if len(slice) < 1 {
		return slice
	}
	return append(slice[:i], slice[i+1:]...)
}
