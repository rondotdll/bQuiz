package parser

type Question struct {
	Prompt  string
	Choices []string
	Answers []string
	Strict  bool
}
