package transformers

import (
	"go-reloaded/internal/pipeline"
	"strings"
)

// ProcessSpaceNormalization normalizes all multiple spaces to single spaces while preserving newlines
func ProcessSpaceNormalization(tokens []pipeline.Token) []pipeline.Token {
	result := []pipeline.Token{}
	
	for _, token := range tokens {
		if token.Type == pipeline.SPACE {
			// Normalize spaces while preserving newlines
			if pipeline.ContainsNewline(token) {
				// Preserve newlines, but normalize spaces
				lines := strings.Split(token.Value, "\n")
				for i, line := range lines {
					lines[i] = strings.TrimSpace(line)
				}
				normalizedValue := strings.Join(lines, "\n")
				result = append(result, pipeline.Token{Type: pipeline.SPACE, Value: normalizedValue})
			} else {
				// Just spaces - normalize to single space
				result = append(result, pipeline.Token{Type: pipeline.SPACE, Value: " "})
			}
		} else {
			result = append(result, token)
		}
	}
	
	return result
}