package pipeline

import (
	"regexp"
	"strings"
	"unicode"
)

// TokenType represents the type of a token
type TokenType int

const (
	WORD TokenType = iota
	SPACE
	PUNCTUATION
	MODIFIER
)

// Token represents a single token in the text
type Token struct {
	Type  TokenType
	Value string
}

// Tokenize splits text into tokens while preserving structure
func Tokenize(text string) []Token {
	if text == "" {
		return []Token{}
	}

	var tokens []Token
	var current strings.Builder
	var currentType TokenType = -1

	// Regex for transformation markers - only valid keywords
	modifierRegex := regexp.MustCompile(`^\((?i:(up|low|cap))(?:\s*,\s*(\d+))?\)|^\((?i:(hex|bin))\)`)

	i := 0
	for i < len(text) {
		char := rune(text[i])

		// Check for transformation markers
		if char == '(' {
			// Look for complete modifier pattern
			remaining := text[i:]
			if match := modifierRegex.FindString(remaining); match != "" {
				// Flush current token if exists
				if current.Len() > 0 {
					tokens = append(tokens, Token{Type: currentType, Value: current.String()})
					current.Reset()
				}
				
				// Add modifier token
				tokens = append(tokens, Token{Type: MODIFIER, Value: match})
				i += len(match)
				currentType = -1
				continue
			}
		}

		var tokenType TokenType
		if unicode.IsSpace(char) {
			tokenType = SPACE
		} else if unicode.IsLetter(char) || unicode.IsDigit(char) {
			tokenType = WORD
		} else {
			tokenType = PUNCTUATION
		}

		// If token type changes, flush current token
		if currentType != -1 && currentType != tokenType {
			tokens = append(tokens, Token{Type: currentType, Value: current.String()})
			current.Reset()
		}

		current.WriteRune(char)
		currentType = tokenType
		i++
	}

	// Flush final token
	if current.Len() > 0 {
		tokens = append(tokens, Token{Type: currentType, Value: current.String()})
	}

	return tokens
}

// RejoinTokens combines tokens back into original text
func RejoinTokens(tokens []Token) string {
	var result strings.Builder
	for _, token := range tokens {
		result.WriteString(token.Value)
	}
	return result.String()
}

// ContainsNewline checks if a space token contains newlines
func ContainsNewline(token Token) bool {
	if token.Type != SPACE {
		return false
	}
	return strings.Contains(token.Value, "\n")
}