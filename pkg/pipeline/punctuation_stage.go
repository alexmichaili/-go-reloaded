package pipeline

import (
	"strings"
)

// ProcessPunctuation normalizes punctuation spacing
func ProcessPunctuation(tokens []string) []string {
	if len(tokens) == 0 {
		return tokens
	}
	
	var result []string
	
	for _, token := range tokens {
		if len(token) == 1 && strings.ContainsRune(".,!?;:", rune(token[0])) {
			// Punctuation - attach to previous word if exists, but not to standalone quotes
			if len(result) > 0 && !strings.HasPrefix(result[len(result)-1], "(") && result[len(result)-1] != "'" && result[len(result)-1] != `"` {
				result[len(result)-1] += token
			} else {
				result = append(result, token)
			}
		} else {
			result = append(result, token)
		}
	}
	
	return result
}