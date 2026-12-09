package tui

import (
	"bQuiz/internal/parser"
	"fmt"
	"image/color"
	"slices"
	"strings"

	gloss "charm.land/lipgloss/v2"
)

func debug(x interface{}) {
	fmt.Println("DEBUG// ", x)
}

func h_float(s string, pos gloss.Position, w int) string {
	return gloss.NewStyle().Width(w).AlignHorizontal(pos).Render(s)
}

// remove an item v from a slice
func remove(slice []int, v int) []int {
	s := slices.Index(slice, v)
	if s == -1 {
		return slice
	}
	return append(slice[:s], slice[s+1:]...)
}

// remove an item from a slice at a index i
func removeAt(slice []int, i int) []int {
	if len(slice) < 1 {
		return slice
	}
	return append(slice[:i], slice[i+1:]...)
}

// Gets pointer to and the index of q in s.
// Returns (nil, -1) if q isn't found
func getScored(s []Scored, q *parser.Question) (*Scored, int) {
	for i, v := range s {
		if v.question == q {
			return &(s[i]), i
		}
	}
	return nil, -1
}

func overlay(a, b string) string {
	result := []rune(a)

	for i, c := range []rune(b) {
		if i >= len(result) {
			result = append(result, c)
		} else if c != ' ' {
			result[i] = c
		}
	}

	return string(result)
}

func GradientForeground(s string, stops ...color.Color) string {
	r := []rune(s)
	gradient := gloss.Blend1D(len(r), stops...)

	var result strings.Builder

	for i, c := range r {
		result.WriteString(
			gloss.NewStyle().
				Foreground(gradient[i]).
				Render(string(c)))
	}

	return result.String()
}
