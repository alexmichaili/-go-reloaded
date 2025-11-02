package pipeline

import (
	"strings"
)

// Process runs the complete text transformation pipeline
func Process(text string) string {
	// Stage 1: Tokenize
	tokens := Tokenize(text)
	
	// Stage 2: Number conversion
	tokens = ProcessNumbers(tokens)
	
	// Stage 3: Article correction
	tokens = ProcessArticles(tokens)
	
	// Stage 4: Case transformation
	tokens = ProcessCase(tokens)
	
	// Stage 5: Punctuation normalization
	tokens = ProcessPunctuation(tokens)
	
	// Stage 6: Quote normalization
	tokens = ProcessQuotes(tokens)
	
	// Join tokens back to text, preserving line breaks
	var result strings.Builder
	for i, token := range tokens {
		if token == "\n" {
			result.WriteString(" \n")
		} else {
			if i > 0 && tokens[i-1] != "\n" {
				result.WriteString(" ")
			}
			result.WriteString(token)
		}
	}
	return result.String()
}