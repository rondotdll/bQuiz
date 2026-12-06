package parser

import "math/rand"

func (q *Question) ShuffleChoices() *Question {
	rand.Shuffle(len(q.Choices), func(i, j int) {
		q.Choices[i], q.Choices[j] = q.Choices[j], q.Choices[i]
	})

	return q
}
