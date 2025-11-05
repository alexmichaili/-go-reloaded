package transformers

import (
	"fmt"
	"go-reloaded/internal/pipeline"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ProcessCaseTransformations applies case transformations (up, low, cap)
func ProcessCaseTransformations(tokens []pipeline.Token) []pipeline.Token {
	result := []pipeline.Token{}

	for i := 0; i < len(tokens); i++ {
		// Look for pattern: word + space + (up)/(low)/(cap) [with optional count]
		if i >= 2 && 
		   tokens[i].Type == pipeline.MODIFIER && 
		   tokens[i-1].Type == pipeline.SPACE && 
		   tokens[i-2].Type == pipeline.WORD {

			modifier := tokens[i].Value
			operation, count, err := ParseTransformationCount(modifier)

			if err == nil && (operation == "up" || operation == "low" || operation == "cap") {
				// Apply transformation going backwards from current position
				wordsTransformed := applyTransformation(result, operation, count)
				
				if wordsTransformed > 0 {
					// Remove the space and modifier tokens
					result = result[:len(result)-1] // Remove space
					continue // Skip modifier
				}
			}
		}

		// Look for pattern: word + (up)/(low)/(cap) [with optional count] (no space)
		if i >= 1 && 
		   tokens[i].Type == pipeline.MODIFIER && 
		   tokens[i-1].Type == pipeline.WORD {

			modifier := tokens[i].Value
			operation, count, err := ParseTransformationCount(modifier)

			if err == nil && (operation == "up" || operation == "low" || operation == "cap") {
				// Apply transformation going backwards from current position
				wordsTransformed := applyTransformation(result, operation, count)
				
				if wordsTransformed > 0 {
					// Skip modifier token
					continue
				}
			}
		}

		// Add token as-is if no transformation applied
		result = append(result, tokens[i])
	}

	return result
}

// applyTransformation applies the transformation going backwards through words
func applyTransformation(tokens []pipeline.Token, operation string, count int) int {
	wordsTransformed := 0
	
	// Go backwards through tokens looking for words to transform
	for i := len(tokens) - 1; i >= 0 && wordsTransformed < count; i-- {
		if tokens[i].Type == pipeline.WORD {
			// Check if we hit punctuation boundary (stop transformation)
			// Only stop at sentence-ending punctuation (. ! ?) and commas
			if wordsTransformed > 0 && i > 0 && tokens[i-1].Type == pipeline.PUNCTUATION {
				punctChar := tokens[i-1].Value
				if punctChar == "." || punctChar == "!" || punctChar == "?" || punctChar == "," {
					break
				}
				// Don't stop at hyphens, apostrophes, etc.
			}
			
			switch operation {
			case "up":
				tokens[i].Value = ApplyUppercase(tokens[i].Value)
			case "low":
				tokens[i].Value = ApplyLowercase(tokens[i].Value)
			case "cap":
				tokens[i].Value = ApplyCapitalize(tokens[i].Value)
			}
			wordsTransformed++
		} else if tokens[i].Type == pipeline.PUNCTUATION {
			// Skip punctuation, don't stop transformation
			continue
		}
	}
	
	return wordsTransformed
}

// ApplyUppercase converts word to uppercase
func ApplyUppercase(word string) string {
	return strings.ToUpper(word)
}

// ApplyLowercase converts word to lowercase
func ApplyLowercase(word string) string {
	return strings.ToLower(word)
}

// ApplyCapitalize capitalizes first letter and lowercases the rest
func ApplyCapitalize(word string) string {
	if len(word) == 0 {
		return word
	}
	
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	// Lowercase the rest of the letters
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

// ParseTransformationCount parses modifiers like (up), (low, 2), (cap, 3)
func ParseTransformationCount(modifier string) (string, int, error) {
	// Remove parentheses
	content := strings.Trim(modifier, "()")
	
	// Check for count pattern: "operation, number"
	re := regexp.MustCompile(`^(up|low|cap)(?:,\s*(\d+))?$`)
	matches := re.FindStringSubmatch(content)
	
	if len(matches) == 0 {
		return "", 0, fmt.Errorf("invalid modifier: %s", modifier)
	}
	
	operation := matches[1]
	count := 1 // default count
	
	if len(matches) > 2 && matches[2] != "" {
		var err error
		count, err = strconv.Atoi(matches[2])
		if err != nil || count <= 0 {
			return "", 0, fmt.Errorf("invalid count in modifier: %s", modifier)
		}
	}
	
	return operation, count, nil
}