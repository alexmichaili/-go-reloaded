package transformers

import (
	"strings"
	"go-reloaded/internal/pipeline"
)

// ProcessPunctuationFormatting fixes punctuation spacing and grouping
func ProcessPunctuationFormatting(tokens []pipeline.Token) []pipeline.Token {
	if len(tokens) == 0 {
		return tokens
	}

	result := []pipeline.Token{}
	
	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		
		// Handle spacing punctuation tokens (not apostrophes)
		if IsSpacingPunctuation(token) {
			// Remove space before punctuation, but preserve newlines
			if len(result) > 0 && result[len(result)-1].Type == pipeline.SPACE {
				spaceToken := result[len(result)-1]
				if pipeline.ContainsNewline(spaceToken) {
					// Preserve newlines, remove trailing spaces before punctuation
					newValue := strings.TrimRight(spaceToken.Value, " \t")
					if newValue != "" {
						result[len(result)-1].Value = newValue
					} else {
						result = result[:len(result)-1]
					}
				} else {
					// Only remove if it's just spaces, no newlines
					result = result[:len(result)-1]
				}
			}
			
			// Add the punctuation
			result = append(result, token)
			
			// Check if this is part of a punctuation group
			groupEnd := findPunctuationGroupEnd(tokens, i)
			
			// Add all spacing punctuation in the group without spaces
			for j := i + 1; j <= groupEnd; j++ {
				if IsSpacingPunctuation(tokens[j]) {
					result = append(result, tokens[j])
				}
				// Skip spaces within punctuation groups
			}
			
			// Add space after punctuation group (if not at end)
			if groupEnd < len(tokens)-1 {
				// Check what comes after the punctuation group
				nextTokenIndex := groupEnd + 1
				if nextTokenIndex < len(tokens) {
					nextToken := tokens[nextTokenIndex]
					if nextToken.Type == pipeline.SPACE {
						// Normalize spaces after punctuation while preserving newlines
						if pipeline.ContainsNewline(nextToken) {
							// Preserve newlines, but normalize spaces
							normalizedValue := strings.ReplaceAll(nextToken.Value, "\n", "\n")
							// Remove extra spaces but keep newlines
							lines := strings.Split(normalizedValue, "\n")
							for i, line := range lines {
								lines[i] = strings.TrimSpace(line)
							}
							normalizedValue = strings.Join(lines, "\n")
							result = append(result, pipeline.Token{Type: pipeline.SPACE, Value: normalizedValue})
						} else {
							// Just spaces - normalize to single space
							result = append(result, pipeline.Token{Type: pipeline.SPACE, Value: " "})
						}
						i = nextTokenIndex // Skip the original space token
					} else {
						// Add single space if no space follows
						result = append(result, pipeline.Token{Type: pipeline.SPACE, Value: " "})
					}
				}
			}
			
			// Skip to end of group
			i = groupEnd
			
			// Skip any spaces after the group
			for i+1 < len(tokens) && tokens[i+1].Type == pipeline.SPACE {
				i++
			}
		} else {
			// Add non-punctuation tokens as-is
			result = append(result, token)
		}
	}
	
	return result
}

// findPunctuationGroupEnd finds the end of a punctuation group starting at index i
func findPunctuationGroupEnd(tokens []pipeline.Token, start int) int {
	end := start
	
	for i := start + 1; i < len(tokens); i++ {
		if IsSpacingPunctuation(tokens[i]) {
			end = i
		} else if tokens[i].Type == pipeline.SPACE {
			// Check if there's more spacing punctuation after this space
			if i+1 < len(tokens) && IsSpacingPunctuation(tokens[i+1]) {
				continue // Skip space, continue looking for punctuation
			} else {
				break // No more punctuation, end of group
			}
		} else {
			break // Hit a word or apostrophe, end of group
		}
	}
	
	return end
}

// IsPunctuation checks if a character is a punctuation mark we handle for spacing
func IsPunctuation(char rune) bool {
	punctuationChars := ".,!?:;"
	for _, p := range punctuationChars {
		if char == p {
			return true
		}
	}
	return false
}

// IsSpacingPunctuation checks if this is punctuation that needs spacing rules
func IsSpacingPunctuation(token pipeline.Token) bool {
	if token.Type != pipeline.PUNCTUATION {
		return false
	}
	// Don't apply spacing rules to apostrophes
	if token.Value == "'" {
		return false
	}
	return IsPunctuation(rune(token.Value[0]))
}