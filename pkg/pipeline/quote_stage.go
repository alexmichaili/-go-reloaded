package pipeline

import "strings"

// ProcessQuotes normalizes single and double quotes
func ProcessQuotes(tokens []string) []string {
	result := make([]string, 0, len(tokens))
	inSingleQuote := false
	inDoubleQuote := false
	quoteStart := -1
	var annotations []string
	
	for _, token := range tokens {
		if token == "'" && !inDoubleQuote {
			if !inSingleQuote {
				// Opening single quote
				inSingleQuote = true
				quoteStart = len(result)
				annotations = nil
			} else {
				// Closing single quote
				if quoteStart < len(result) {
					quoteContent := result[quoteStart:]
					// Check if last token has punctuation attached
					if len(quoteContent) > 0 {
						lastToken := quoteContent[len(quoteContent)-1]
						if len(lastToken) > 1 && strings.ContainsRune(".,!?;:", rune(lastToken[len(lastToken)-1])) {
							// Separate punctuation from content
							punct := string(lastToken[len(lastToken)-1])
							quoteContent[len(quoteContent)-1] = lastToken[:len(lastToken)-1]
							quoted := "'" + strings.Join(quoteContent, " ") + "'" + punct
							result = result[:quoteStart]
							result = append(result, quoted)
						} else {
							quoted := "'" + strings.Join(quoteContent, " ") + "'"
							result = result[:quoteStart]
							result = append(result, quoted)
						}
					}
					result = append(result, annotations...)
				}
				inSingleQuote = false
			}
		} else if token == `"` && !inSingleQuote {
			if !inDoubleQuote {
				// Opening double quote
				inDoubleQuote = true
				quoteStart = len(result)
				annotations = nil
			} else {
				// Closing double quote
				if quoteStart < len(result) {
					quoteContent := result[quoteStart:]
					quoted := `"` + strings.Join(quoteContent, " ") + `"`
					result = result[:quoteStart]
					result = append(result, quoted)
					result = append(result, annotations...)
				}
				inDoubleQuote = false
			}
		} else if (inSingleQuote || inDoubleQuote) && (strings.HasPrefix(token, "(") && strings.HasSuffix(token, ")")) {
			// Store annotation for later processing
			annotations = append(annotations, token)
		} else {
			result = append(result, token)
		}
	}
	
	// Post-process to move punctuation inside double quotes only
	for i := 0; i < len(result)-1; i++ {
		if strings.HasPrefix(result[i], `"`) && strings.HasSuffix(result[i], `"`) {
			// Check if next token is punctuation
			if len(result[i+1]) == 1 && strings.ContainsRune(".,!?;:", rune(result[i+1][0])) {
				// Move punctuation inside quote
				quote := result[i]
				punct := result[i+1]
				result[i] = quote[:len(quote)-1] + punct + `"`
				// Remove the punctuation token
				result = append(result[:i+1], result[i+2:]...)
			}
		}
	}
	
	return result
}