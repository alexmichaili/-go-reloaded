package pipeline

import (
	"strings"
	"unicode"
)

// Tokenize splits text into tokens, preserving punctuation and annotations
func Tokenize(text string) []string {
	var tokens []string
	var current strings.Builder
	
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		
		if r == '\n' {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			tokens = append(tokens, "\n")
		} else if unicode.IsSpace(r) {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else if r == '(' {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			// Find matching closing parenthesis
			j := i + 1
			for j < len(runes) && runes[j] != ')' {
				j++
			}
			if j < len(runes) {
				tokens = append(tokens, string(runes[i:j+1]))
				i = j
			} else {
				current.WriteRune(r)
			}
		} else if strings.ContainsRune(".,!?;:'", r) {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			tokens = append(tokens, string(r))
		} else {
			current.WriteRune(r)
		}
	}
	
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	
	return tokens
}